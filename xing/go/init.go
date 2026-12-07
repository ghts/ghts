package xing

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	lb "github.com/ghts/ghts/lib"
	ep "github.com/ghts/ghts/lib/external_process"
	"github.com/ghts/ghts/lib/nanomsg"
	"github.com/ghts/ghts/xing/base"
	"github.com/mitchellh/go-ps"
)

func F초기화(서버_구분 xt.T서버_구분, 로그인_정보 *xt.S로그인_정보) (에러 error) {
	defer lb.S예외처리{M에러: &에러}.S실행()

	xt.F서버_구분_설정(서버_구분)
	F소켓_생성()
	F초기화_Go루틴()
	lb.F확인1(f초기화_DLL32(로그인_정보))
	lb.F확인1(F접속_로그인())
	lb.F조건부_패닉(!f초기화_작동_확인(), "초기화 작동 확인 실패.")
	lb.F확인1(F전송_제한_전체_초기화())
	lb.F확인1(F종목_정보_설정())
	lb.F확인1(F전일_당일_설정())

	lb.F문자열_출력("** Xing API 초기화 완료 **")

	return nil
}

func F소켓_생성() {
	소켓REP_TR콜백 = lb.F확인2(nano.NewNano소켓REP(xt.F주소_콜백()))
}

func F초기화_Go루틴() {
	ch초기화 := make(chan lb.T신호, 1)
	go Go루틴_관리(ch초기화)
	<-ch초기화
}

func f초기화_DLL32(로그인_정보 *xt.S로그인_정보) (에러 error) {
	defer lb.S예외처리{M에러: &에러}.S실행()

	if !lb.F인터넷에_접속됨() {
		return lb.New에러("인터넷 접속 상태를 확인하십시오.")
	}

	switch runtime.GOOS {
	case "windows":
		if 에러 := DLL32_빌드(); 에러 != nil {
			panic(lb.New에러with출력("dll32_xing.exe 빌드 에러 발생.\n%v", 에러))
		} else if lb.F파일_없음(DLL32_실행_화일_경로()) {
			panic(lb.New에러with출력("빌드된 실행 화일 찾을 수 없음. '%v'", DLL32_실행_화일_경로()))
		}

		// DLL32 자식 프로세스 전용 환경 변수.
		// 이미 현재 프로세스 환경에 있는 값(서버 구분·소켓 주소·설정화일 경로 등)은 그대로 승계됨.
		// 현재 프로세스 환경에 없는 GOARCH와 로그인 정보만 전달.
		환경_변수_모음 := make(map[string]string)
		환경_변수_모음[xt.P환경변수_로그인_ID] = 로그인_정보.M로그인_ID
		환경_변수_모음[xt.P환경변수_로그인_암호] = 로그인_정보.M로그인_암호
		환경_변수_모음[xt.P환경변수_인증서_암호] = 로그인_정보.M인증서_암호
		환경_변수_모음[xt.P환경변수_계좌_비밀번호] = 로그인_정보.M계좌_비밀번호
		환경_변수_모음[xt.P환경변수_모의투자_암호] = 로그인_정보.M모의투자_암호

		프로세스ID_DLL32 = lb.F확인2(ep.F외부_프로세스_실행with환경_변수(DLL32_실행_화일_경로(), 환경_변수_모음))

		switch 신호 := <-ch신호_DLL32_초기화; 신호 {
		case lb.P신호_DLL32_초기화:
			// XingAPI 초기화 성공.
		case lb.P신호_DLL32_초기화_실패:
			// 자식 프로세스는 이미 스스로 종료됨. 원인은 자식 프로세스 콘솔 출력 참조.
			return lb.New에러("DLL32 프로세스 XingAPI 초기화 실패.")
		default:
			return lb.New에러("DLL32 초기화 신호 예상하지 못함 : '%v'", 신호)
		}
	default:
		lb.F문자열_출력("*********************************************\n"+
			"현재 OS(%v)에서는 'dll32_xing.exe'를 수동으로 실행해야 합니다.\n"+
			"*********************************************", runtime.GOOS)
	}

	return nil
}

func DLL32_실행_화일_경로() string {
	if 현재_디렉토리, 에러 := os.Getwd(); 에러 != nil {
		return ""
	} else {
		return filepath.Join(현재_디렉토리, "dll32_xing.exe")
	}
}

func DLL32_소스_코드_화일_경로() string {
	return filepath.Join(os.Getenv("USERPROFILE"), `go\src\github.com\ghts\ghts\xing\dll32\dll32_xing.go`)
}

func DLL32_빌드() error {
	if lb.F파일_없음(DLL32_소스_코드_화일_경로()) {
		return nil // 컴파일 준비되어 있지 않으면 이미 존재하는 실행 화일 그대로 사용.
	}

	// 빌드 실패 시 기존 실행 화일이 유실되지 않도록
	// 임시 화일로 빌드한 뒤 성공 시에만 os.Rename으로 원자적 교체한다.
	임시_화일_경로 := DLL32_실행_화일_경로() + ".tmp"

	명령어 := exec.Command("go", "build", "-o", 임시_화일_경로, "github.com/ghts/ghts/xing/dll32")
	명령어.Env = append(os.Environ(), "GOARCH=386", "CGO_ENABLED=0")

	if 에러 := 명령어.Run(); 에러 != nil {
		os.Remove(임시_화일_경로) // 빌드 실패하면 임시 화일 삭제. (정리 실패는 무시).
		return 에러
	} else if 에러 = os.Rename(임시_화일_경로, DLL32_실행_화일_경로()); 에러 != nil {
		os.Remove(임시_화일_경로) // 임시 화일 정리(정리 실패는 무시).
		return lb.New에러("빌드된 임시 실행 화일을 '%v'로 교체 실패 : '%v'", DLL32_실행_화일_경로(), 에러)
	}

	return nil
}

func F접속_로그인() (에러 error) {
	if !F확인_TR소켓() {
		return lb.New에러("DLL32 프로세스 REP소켓 접속 불가.")
	}

	질의값 := lb.New질의값_정수(lb.TR접속, "", int(xt.F서버_구분()))
	i응답값 := lb.F확인2(F질의(질의값).G해석값(0))

	if 응답값, ok := i응답값.(lb.T신호); !ok {
		return lb.New에러("F접속_로그인() 예상하지 못한 자료형 : '%T'", i응답값)
	} else if 응답값 != lb.P신호_OK {
		return lb.New에러("예상하지 못한 응답값 : '%v'", 응답값)
	}

	// 로그인 결과는 DLL32에서 비동기 콜백(P신호_DLL32_LOGIN)으로 전달된다.
	// 단, 성공 콜백만 전송되고 실패(모의투자 기간 만료·계좌 잠금·비밀번호 불일치 등)
	// 경우에는 신호를 보내지 않으므로, 무한 대기 시 프로세스가 영구히 동결된다.
	// 따라서 타임아웃으로 대기하여 실패 시 구체적 에러를 반환한다.
	select {
	case <-ch신호_DLL32_로그인:
		return nil // 로그인 성공 신호 수신.
	case <-time.After(lb.P30초):
		return lb.New에러("F접속_로그인 : 로그인 타임아웃")
	}
}

func f초기화_작동_확인() (작동_여부 bool) {
	defer lb.S예외처리{M에러_실행: func() { 작동_여부 = false }}.S실행()

	ch확인 := make(chan bool, 1)
	ch타임아웃 := time.After(lb.P1분)

	go f접속_확인(ch확인)
	go f시간_일치_확인(ch확인)

	for range 2 {
		select {
		case 결과 := <-ch확인:
			if !결과 {
				return false
			}
		case <-ch타임아웃:
			lb.F에러_출력("f초기화_작동_확인() 타임아웃.")
			return false
		}
	}

	return true
}

func F확인_TR소켓() bool {
	var 마지막_에러 error

	for range 100 {
		응답 := F질의(lb.New질의값_기본형(xt.TR소켓_테스트, ""), lb.P5초)
		if 에러 := 응답.G에러(); 에러 == nil {
			return true
		} else {
			마지막_에러 = 에러
		}

		lb.F대기(lb.P1초)
	}

	lb.F에러_출력("F확인_TR소켓() : DLL32 프로세스 REP소켓 접속 확인 실패.\n%v", 마지막_에러)

	return false
}

func f접속_확인(ch완료 chan bool) {
	for range 10 {
		if 접속됨, 에러 := F접속됨(); 에러 == nil && 접속됨 {
			break
		} else if 에러 != nil {
			lb.F에러_출력(에러)
		}

		lb.F대기(lb.P1초)
	}

	if 접속됨, 에러 := F접속됨(); 에러 != nil {
		ch완료 <- false
	} else {
		ch완료 <- 접속됨
	}
}

func f시간_일치_확인(ch완료 chan bool) {
	if _, 존재함 := f초당_전송_제한_읽기(xt.TR시간_조회_t0167); !존재함 {
		func() {
			전송_제한_잠금.Lock()
			defer 전송_제한_잠금.Unlock()

			tr코드별_전송_제한_1초[xt.TR시간_조회_t0167] = lb.New전송_권한(xt.TR시간_조회_t0167, 5, lb.P1초)
		}()
	}

	for range 10 {
		시각, 에러 := (<-TrT0167_시각_조회()).G값()

		if 에러 != nil || 시각.Equal(time.Time{}) {
			lb.F대기(lb.P3초)
			continue
		} else if 차이 := time.Since(시각); 차이 < -1*lb.P10분 || 차이 > lb.P10분 {
			lb.F에러_출력("서버와 시스템 시각 불일치 : 차이 '%v'분", 차이.Minutes())
			ch완료 <- false
			return
		} else {
			ch완료 <- true
			return
		}
	}

	lb.F에러_출력("서버 시각 확인 반복 재시도  실패.")
	ch완료 <- false
}

func F전일_당일_설정() (에러 error) {
	for range 3 {
		if 에러 = f전일_당일_설정(); 에러 == nil {
			return nil
		}
	}

	return lb.New에러("전일/당일 설정 중 에러 발생.")
}

func f전일_당일_설정() (에러 error) {
	defer lb.S예외처리{M에러: &에러}.S실행()

	const 수량 = 3

	질의값_기간별_조회 := xt.NewT1305_현물_기간별_조회_질의값("069500", xt.P일주월_일, 수량, xt.P거래소_KRX, "")
	수신값 := lb.F확인2(F질의_단일TR[xt.T1305_현물_기간별_조회_응답](질의값_기간별_조회))

	lb.F조건부_패닉(수신값.M헤더.M수량 != int64(수량), "예상하지 못한 수량 : '%v' '%v'", 수신값.M헤더.M수량, 수량)
	lb.F조건부_패닉(len(수신값.M반복값_모음.M배열) != 수량, "예상하지 못한 수량 : '%v' '%v'", len(수신값.M반복값_모음.M배열), 수량)
	lb.F조건부_패닉(수신값.M반복값_모음.M배열[0].M일자.Before(수신값.M반복값_모음.M배열[1].M일자), "예상하지 못한 순서")

	당일 := 수신값.M반복값_모음.M배열[0].M일자
	전일 := 수신값.M반복값_모음.M배열[1].M일자
	xt.F전일_당일_설정(전일, 당일)

	return nil
}

func DLL32_종료됨() bool {
	프로세스, 에러 := ps.FindProcess(프로세스ID_DLL32)
	포트_닫힘_C함수_호출 := lb.F포트_닫힘_확인(xt.F주소_DLL32())

	return 프로세스 == nil && 에러 == nil && 포트_닫힘_C함수_호출
}

func DLL32_종료() (에러 error) {
	// 에러 출력은 호출부(F종료)가 담당하므로 여기서 숨긴다.
	defer lb.S예외처리{M에러: &에러, M출력_숨김: new(true)}.S실행()

	if !DLL32_종료됨() {
		소켓REQ := 소켓REQ_저장소.G소켓()
		if 소켓REQ == nil {
			return lb.New에러("DLL32 종료 : 소켓REQ 획득 실패")
		} else if 송신_에러 := 소켓REQ.S송신(lb.P변환형식_기본값, lb.New질의값_기본형(lb.TR종료, "")); 송신_에러 != nil {
			return 송신_에러
		}

		소켓REQ_저장소.S회수(소켓REQ)
		lb.F대기(lb.P10초)
	}

	ch타임아웃 := time.After(lb.P30초)

	select {
	case <-ch신호_DLL32_종료:
	case <-ch타임아웃:
		return lb.New에러with출력("DLL32 종료 타임아웃")
	}

	for range 10 {
		if DLL32_종료됨() {
			break
		}

		_ = ep.F프로세스_종료by프로세스ID(프로세스ID_DLL32)
		lb.F대기(lb.P1초)
	}

	return nil
}

func F종료() {
	func() {
		defer lb.S예외처리{}.S실행()

		종료_잠금.Lock()
		defer func() {
			종료_시각.S값(lb.F지금())
			종료_잠금.Unlock()
		}()

		if lb.F지금().Before(종료_시각.G값().Add(lb.P3분)) {
			return // 중복 실행 방지.
		} else if 에러 := DLL32_종료(); 에러 != nil {
			lb.F문자열_출력("DLL32 종료 실패 : %v", 에러)
		}

		F소켓_정리()

		종료_기한 := lb.F지금().Add(lb.P1분)

		select {
		case <-Ch모니터링_루틴_종료:
			//lb.F문자열_출력("모니터링 루틴 종료.")
		case <-time.After(time.Until(종료_기한)):
			//lb.F문자열_출력("종료 타임아웃.")
		}

	반복문:
		for i := 0; i < V콜백_도우미_수량; i++ {
			남은_시간 := time.Until(종료_기한)
			if 남은_시간 <= 0 {
				//lb.F문자열_출력("종료 타임아웃.")
				break
			}

			select {
			case <-Ch콜백_도우미_종료:
				//lb.F문자열_출력("콜백 루틴 %v/%v 종료.", i+1, V콜백_도우미_수량)
			case <-time.After(남은_시간):
				//lb.F문자열_출력("종료 타임아웃.")
				break 반복문
			}
		}
	}()
}

func F소켓_정리() {
	// 소켓 닫기 전 '공통_종료_채널' 먼저 닫아야 에러 로그 스팸 방지됨.
	lb.F공통_종료_채널_닫기()

	lb.F패닉억제_호출(소켓REP_TR콜백.Close)
	소켓REQ_저장소.S정리()
}

func F전송_제한_전체_초기화() (에러 error) {
	defer lb.S예외처리{M에러: &에러}.S실행()

	전송_제한_초기화_잠금.Lock()
	defer 전송_제한_초기화_잠금.Unlock()

	if f전체TR_전송_제한_초기화_완료() {
		return nil
	}

	TR코드_모음 := []string{
		xt.TR현물계좌_총평가_CSPAQ12200,
		xt.TR현물계좌_잔고내역_조회_CSPAQ12300,
		xt.TR현물계좌_주문체결내역_조회_CSPAQ13700,
		xt.TR현물계좌_예수금_주문가능금액_CSPAQ22200,
		xt.TR현물_정상_주문_CSPAT00600,
		xt.TR현물_정정_주문_CSPAT00700,
		xt.TR현물_취소_주문_CSPAT00800,
		xt.TR현물_당일_매매일지_t0150,
		xt.TR현물_일자별_매매일지_t0151,
		xt.TR시간_조회_t0167,
		xt.TR현물_체결_미체결_조회_t0425,
		xt.TR현물_호가_조회_t1101,
		xt.TR현물_시세_조회_t1102,
		xt.TR현물_기간별_조회_t1305,
		xt.TR현물_당일_전일_분틱_조회_t1310,
		xt.TR관리_불성실_투자유의_조회_t1404,
		xt.TR투자경고_매매정지_정리매매_조회_t1405,
		xt.TR초저유동성_조회_t1410,
		xt.TR_ETF_시세_조회_t1901,
		xt.TR_ETF_시간별_추이_t1902,
		xt.TR_ETF_LP호가_조회_t1906,
		xt.TR기업정보_요약_t3320,
		xt.TR재무순위_종합_t3341,
		xt.TR현물_멀티_현재가_조회_t8407,
		xt.TR현물_차트_일주월년_t8410,
		xt.TR현물_차트_틱_t8411,
		xt.TR현물_차트_분_t8412,
		xt.TR증시_주변_자금_추이_t8428,
		xt.TR현물_종목_조회_t8436}

	return f전송_제한_초기화(TR코드_모음)
}

func F전송_제한_단일_초기화(TR코드 string) (에러 error) {
	defer lb.S예외처리{M에러: &에러}.S실행()

	전송_제한_초기화_잠금.Lock()
	defer 전송_제한_초기화_잠금.Unlock()

	if f단일TR_전송_제한_초기화_완료(TR코드) {
		return nil
	}

	return f전송_제한_초기화([]string{TR코드})
}

func f전송_제한_초기화(TR코드_모음 []string) (에러 error) {
	// 중복 제거
	TR코드_맵 := make(map[string]lb.S비어있음)
	for _, TR코드 := range TR코드_모음 {
		TR코드_맵[TR코드] = lb.S비어있음{}
	}

	TR코드_모음 = lb.F맵_키_모음(TR코드_맵)
	획득_완료 := false

	for range 10 {
		응답 := F질의(lb.New질의값_문자열_모음(xt.TR코드별_전송_제한, "", TR코드_모음), lb.P5초)
		if 응답_에러 := 응답.G에러(); 응답_에러 != nil {
			// 일시적인 조회 에러(5초 타임아웃, 소켓 일시 중첩 등)도 쿼터 0 케이스와 동일하게 취급한다.
			// 즉시 패닉하지 않고 로그 출력 후 1초 대기했다가 재시도한다. 루프 종료 시에도
			// 획득_완료가 false이면 아래에서 에러를 반환해 초기화 실패를 제대로 전파한다.
			lb.F에러_출력("f전송_제한_초기화 : 전송 제한 정보 조회 중 일시적 에러 발생. 1초 후 재시도합니다. 원인: %v", 응답_에러)
			lb.F대기(lb.P1초)
			continue
		}

		획득_완료 = func() bool {
			전송_제한_잠금.Lock()
			defer 전송_제한_잠금.Unlock()

			전송_제한_정보_모음 = new(xt.TR코드별_전송_제한_정보_모음)
			lb.F확인1(응답.G값(0, 전송_제한_정보_모음))
			lb.F조건부_패닉(len(TR코드_모음) != len(전송_제한_정보_모음.M맵),
				"서로 다른 길이 : '%v' '%v'", len(TR코드_모음), len(전송_제한_정보_모음.M맵))

			for _, 전송_제한_정보 := range 전송_제한_정보_모음.M맵 {
				if 전송_제한_정보.M초당_전송_제한 > 0 || 전송_제한_정보.M10분당_전송_제한 > 0 {
					return true
				}
			}

			return false
		}()

		if 획득_완료 {
			break
		}

		lb.F대기(lb.P1초)
	}

	if !획득_완료 {
		return lb.New에러("f전송_제한_초기화 : 코드별 전송 제한 정보 획득 실패.")
	}

	전송_제한_잠금.Lock()
	defer 전송_제한_잠금.Unlock()

	for TR코드, 전송_제한_정보 := range 전송_제한_정보_모음.M맵 {
		if 전송_제한_정보.M초_베이스 > 0 {
			if 전송_권한, 존재함 := tr코드별_전송_제한_1초[TR코드]; 존재함 {
				전송_권한.S수량_간격_변경(1, lb.P1초*time.Duration(전송_제한_정보.M초_베이스))
				tr코드별_전송_제한_1초[TR코드] = 전송_권한
			} else {
				tr코드별_전송_제한_1초[TR코드] = lb.New전송_권한(TR코드, 1, lb.P1초*time.Duration(전송_제한_정보.M초_베이스))
			}
		} else if 전송_제한_정보.M초당_전송_제한 > 0 {
			if 전송_권한, 존재함 := tr코드별_전송_제한_1초[TR코드]; 존재함 {
				전송_권한.S수량_간격_변경(전송_제한_정보.M초당_전송_제한, lb.P1초)
				tr코드별_전송_제한_1초[TR코드] = 전송_권한
			} else {
				tr코드별_전송_제한_1초[TR코드] = lb.New전송_권한(TR코드, 전송_제한_정보.M초당_전송_제한, lb.P1초)
			}
		}

		if 전송_제한_정보.M10분당_전송_제한 > 0 {
			// 전송_제한_잠금(Lock)을 이미 가지고 있는 상태이므로 f10분당_전송_제한_읽기(RLock)를 호출하면
			// 같은 RWMutex 자기 자신 데드락이 발생함. 위의 1초 분기처럼 맵을 직접 접근.
			if 전송_권한, 존재함 := tr코드별_전송_제한_10분[TR코드]; 존재함 {
				전송_권한.S수량_간격_변경(전송_제한_정보.M10분당_전송_제한, lb.P10분)
				tr코드별_전송_제한_10분[TR코드] = 전송_권한
			} else {
				전송_권한 = lb.New전송_권한(TR코드, 전송_제한_정보.M10분당_전송_제한, lb.P10분)

				// 지난 10분간 이미 전송한 수량을 반영.
				// G획득()은 잠금을 해제하지 않는 것이 설계이므로(해제는 S기록()에서 수행)
				// S기록()과 짝을 이루어 호출하지 않으면 다음 G획득()에서 데드락 발생.
				// 단, G획득()이 실제 용량을 넘으면 블로킹 발생하므로 그 이하로 제한한다.
				반영_수량 := lb.F최소값(전송_제한_정보.M10분간_전송한_수량, 전송_권한.G남은_수량())
				for range 반영_수량 {
					전송_권한.G획득()
					전송_권한.S기록()
				}

				tr코드별_전송_제한_10분[TR코드] = 전송_권한
			}
		}
	}

	return nil
}

func f전체TR_전송_제한_초기화_완료() bool {
	전송_제한_잠금.RLock()
	defer 전송_제한_잠금.RUnlock()

	return len(tr코드별_전송_제한_1초) > 1 && len(tr코드별_전송_제한_10분) > 0
}

func f단일TR_전송_제한_초기화_완료(TR코드 string) bool {
	_, 존재함1 := f초당_전송_제한_읽기(TR코드)
	_, 존재함2 := f10분당_전송_제한_읽기(TR코드)

	return 존재함1 || 존재함2
}
