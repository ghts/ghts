package xing

import (
	"regexp"
	"strings"

	lb "github.com/ghts/ghts/lib"
	"github.com/ghts/ghts/lib/trade"
	xt "github.com/ghts/ghts/xing/base"
)

// f종목코드_모음_추출 : 종목 모음에서 종목코드 슬라이스를 추출.
func f종목코드_모음_추출(모음 []*lb.S종목) []string {
	종목코드_모음 := make([]string, len(모음))

	for i, 종목 := range 모음 {
		종목코드_모음[i] = 종목.G코드()
	}

	return 종목코드_모음
}

func F종목코드_모음_전체() []string {
	정보 := f종목_정보()
	lb.F조건부_패닉(정보 == nil || len(정보.M전체) == 0, "xing 초기화 안 됨.")

	return f종목코드_모음_추출(정보.M전체)
}

func F종목코드_모음_KOSPI() []string {
	정보 := f종목_정보()
	lb.F조건부_패닉(정보 == nil || len(정보.M코스피) == 0, "xing 초기화 안 됨.")

	return f종목코드_모음_추출(정보.M코스피)
}

func F종목코드_모음_KOSDAQ() []string {
	정보 := f종목_정보()
	lb.F조건부_패닉(정보 == nil || len(정보.M코스닥) == 0, "xing 초기화 안 됨.")

	return f종목코드_모음_추출(정보.M코스닥)
}

func F종목코드_모음_ETF() []string {
	정보 := f종목_정보()
	lb.F조건부_패닉(정보 == nil || len(정보.ETF) == 0, "xing 초기화 안 됨.")

	return f종목코드_모음_추출(정보.ETF)
}

func F종목코드_모음_ETN() []string {
	정보 := f종목_정보()
	lb.F조건부_패닉(정보 == nil || len(정보.ETN) == 0, "xing 초기화 안 됨.")

	return f종목코드_모음_추출(정보.ETN)
}

func F질의값_종목코드_검사(질의값_원본 lb.I질의값) (에러 error) {
	defer lb.S예외처리{M에러: &에러}.S실행()

	switch 질의값 := 질의값_원본.(type) {
	case lb.I종목코드:
		lb.F조건부_패닉(!F종목코드_존재함(질의값.G종목코드()),
			"존재하지 않는 종목코드 : '%v'", 질의값.G종목코드())
	case lb.I종목코드_모음:
		종목코드_모음 := 질의값.G종목코드_모음()

		for _, 종목코드 := range 종목코드_모음 {
			lb.F조건부_패닉(!F종목코드_존재함(종목코드), "존재하지 않는 종목코드 : '%v'", 종목코드)
		}
	}

	return nil
}

func F종목코드_존재함(종목코드 string) bool {
	종목, 에러 := F종목by코드(종목코드)

	return 에러 == nil && 종목 != nil
}

func F종목코드_검사(종목코드 string) error {
	_, 에러 := F종목by코드(종목코드)

	return 에러
}

// F종목_정보_설정 : 종목 정보를 (재)조회하여 스냅샷으로 원자 교체한다.
// 실패 시 기존 스냅샷은 유지된다.
func F종목_정보_설정() (에러 error) {
	종목정보_초기화_잠금.Lock()
	defer 종목정보_초기화_잠금.Unlock()

	return f종목_정보_설정_실행()
}

// f종목_정보_설정_실행 : TR 조회 + 스냅샷 Store.
// 반드시 종목정보_초기화_잠금 상태에서 호출할 것 (중복 TR 조회 방지).
func f종목_정보_설정_실행() (에러 error) {
	defer lb.S예외처리{M에러: &에러}.S실행()

	// 당일 이미 설정된 경우 TR 재조회 생략.
	if s := 종목정보_저장소.Load(); s != nil && len(s.M전체) > 0 && s.M설정일.Equal(lb.F금일()) {
		return nil
	}

	종목_정보_모음 := lb.F확인2(TrT8436_주식종목_조회(lb.P시장구분_전체))

	종목정보_저장소.Store(new종목_정보_저장소(종목_정보_모음))

	return nil
}

// new종목_정보_저장소 : 전역 상태와 잠금에 접근하지 않는 순수 생성자 함수이다.
func new종목_정보_저장소(종목_정보_모음 []*xt.T8436_현물_종목조회_응답_반복값) *s종목_정보_저장소 {
	저장소 := &s종목_정보_저장소{
		M설정일:   lb.F금일(),
		M전체:    make([]*lb.S종목, 0, len(종목_정보_모음)),
		M맵_전체:  make(map[string]*lb.S종목, len(종목_정보_모음)),
		M코스피:   make([]*lb.S종목, 0),
		M맵_코스피: make(map[string]*lb.S종목),
		M코스닥:   make([]*lb.S종목, 0),
		M맵_코스닥: make(map[string]*lb.S종목),
		ETF:    make([]*lb.S종목, 0),
		M맵_ETF: make(map[string]*lb.S종목),
		ETN:    make([]*lb.S종목, 0),
		M맵_ETN: make(map[string]*lb.S종목),
		M특수_맵:  make(map[string]*lb.S종목),
		M기준가_맵: make(map[string]int64, len(종목_정보_모음)),
		M하한가_맵: make(map[string]int64, len(종목_정보_모음)),
	}

	for _, s := range 종목_정보_모음 {
		종목 := lb.New종목with가격정보(s.M종목코드, s.M종목명, s.M시장구분, s.M전일가, s.M상한가, s.M하한가, s.M기준가)

		저장소.M전체 = append(저장소.M전체, 종목)
		저장소.M맵_전체[종목.G코드()] = 종목
		저장소.M기준가_맵[s.M종목코드] = s.M기준가
		저장소.M하한가_맵[s.M종목코드] = s.M하한가

		switch s.M시장구분 {
		case lb.P시장구분_코스피:
			저장소.M코스피 = append(저장소.M코스피, 종목)
			저장소.M맵_코스피[종목.G코드()] = 종목
		case lb.P시장구분_코스닥:
			저장소.M코스닥 = append(저장소.M코스닥, 종목)
			저장소.M맵_코스닥[종목.G코드()] = 종목
		case lb.P시장구분_ETF:
			저장소.ETF = append(저장소.ETF, 종목)
			저장소.M맵_ETF[종목.G코드()] = 종목
		case lb.P시장구분_ETN:
			저장소.ETN = append(저장소.ETN, 종목)
			저장소.M맵_ETN[종목.G코드()] = 종목
		default:
			// PASS. 코드 검사 통과를 위해서 default문 추가.
		}

		// 미분류(Unknown)는 '펀드'임.
		switch s.M증권그룹 {
		case xt.P증권그룹_Unknown,
			xt.P증권그룹_예탁증서,
			xt.P증권그룹_증권투자회사_뮤추얼펀드,
			xt.P증권그룹_Reits종목,
			xt.P증권그룹_선박투자회사,
			xt.P증권그룹_인프라투융자회사,
			xt.P증권그룹_해외ETF,
			xt.P증권그룹_해외원주:
			저장소.M특수_맵[s.M종목코드] = 종목
		}
	}

	return 저장소
}

// f종목_정보 : 현재 스냅샷을 원자적으로 반환. 없거나 전일 이하이면 (재)설정한다.
// 읽기 경로의 정상 흐름은 잠금 없이(원자 로드 1회) 통과한다.
func f종목_정보() *s종목_정보_저장소 {
	if s := 종목정보_저장소.Load(); s != nil && s.M설정일.Equal(lb.F금일()) {
		return s
	}

	// 지연 초기화: 여러 루틴이 동시에 들어와도 TR 조회는 1회만.
	종목정보_초기화_잠금.Lock()
	defer 종목정보_초기화_잠금.Unlock()

	if s := 종목정보_저장소.Load(); s != nil && s.M설정일.Equal(lb.F금일()) {
		return s
	}

	_ = f종목_정보_설정_실행() // 실패 시 기존(전일) 스냅샷 유지. 에러는 S예외처리에서 출력됨.

	return 종목정보_저장소.Load()
}

func F종목by코드(종목코드 string) (종목 *lb.S종목, 에러 error) {
	정보 := f종목_정보()

	if 정보 == nil || len(정보.M맵_전체) == 0 {
		return nil, lb.New에러("xing 모듈 초기화 되지 않음.")
	}

	종목코드 = trade.F종목코드_보정(종목코드)

	if F채권_종목_여부(종목코드) {
		return nil, lb.New에러("%v : 채권 종목입니다.", 종목코드)
	}

	종목, ok := 정보.M맵_전체[종목코드]

	if !ok {
		return nil, lb.New에러("해당 종목코드가 존재하지 않습니다. '%v'", 종목코드)
	}

	return 종목, nil
}

func F종목명by코드(종목코드 string) (종목명 string, 에러 error) {
	if 종목, 에러 := F종목by코드(종목코드); 에러 != nil {
		return "", 에러
	} else if 종목명 := 종목.G이름(); 종목명 == "" {
		return "", lb.New에러("%v : 종목명 없음", 종목코드)
	} else {
		return 종목명, nil
	}
}

// F하한가by종목코드 : 종목코드로 하한가 조회. (테스트 등 전역 맵 직접 참조 대체용)
func F하한가by종목코드(종목코드 string) (int64, bool) {
	if s := 종목정보_저장소.Load(); s != nil {
		값, ok := s.M하한가_맵[종목코드]
		return 값, ok
	}

	return 0, false
}

func F임의_종목() *lb.S종목 {
	if 정보 := f종목_정보(); 정보 != nil {
		return f임의_종목_추출(정보.M전체)
	}

	return nil
}

func F임의_종목_코스피_주식() *lb.S종목 {
	if 정보 := f종목_정보(); 정보 != nil {
		return f임의_종목_추출(정보.M코스피)
	}

	return nil
}

func F임의_종목_코스닥_주식() *lb.S종목 {
	if 정보 := f종목_정보(); 정보 != nil {
		return f임의_종목_추출(정보.M코스닥)
	}

	return nil
}

func F임의_종목_ETF() *lb.S종목 {
	if 정보 := f종목_정보(); 정보 != nil {
		return f임의_종목_추출(정보.ETF)
	}

	return nil
}

func f임의_종목_추출(종목_모음 []*lb.S종목) *lb.S종목 {
	if len(종목_모음) == 0 {
		return nil
	}

	return 종목_모음[lb.F임의_범위_이내_정수값(0, len(종목_모음)-1)].G복제본()
}

func F코스피_종목_여부(종목코드 string) bool {
	정보 := f종목_정보()
	if 정보 == nil {
		return false
	}

	_, 존재함 := 정보.M맵_코스피[trade.F종목코드_보정(종목코드)]

	return 존재함
}

func F코스닥_종목_여부(종목코드 string) bool {
	정보 := f종목_정보()
	if 정보 == nil {
		return false
	}

	_, 존재함 := 정보.M맵_코스닥[trade.F종목코드_보정(종목코드)]

	return 존재함
}

// ETF_ETN_종목_여부 : 종목이 ETF 또는 ETN인지 여부.
// 1차적으로 T8436 시장구분(ETF/ETN)으로 판단하며, 종목명은 2차 안전 장치이다.
func ETF_ETN_종목_여부(종목코드 string) bool {
	정보 := f종목_정보()
	if 정보 != nil {
		if _, 존재함 := 정보.M맵_ETF[trade.F종목코드_보정(종목코드)]; 존재함 {
			return true
		} else if _, 존재함 = 정보.M맵_ETN[trade.F종목코드_보정(종목코드)]; 존재함 {
			return true
		}
	}

	종목, 에러 := F종목by코드(종목코드)
	if 에러 != nil {
		return false
	}

	switch {
	case 종목.G시장구분() == lb.P시장구분_ETF,
		종목.G시장구분() == lb.P시장구분_ETN,
		strings.Contains(종목.G이름(), "ETN"),
		strings.HasPrefix(종목.G이름(), "KODEX "),
		strings.HasPrefix(종목.G이름(), "TIGER "),
		strings.HasPrefix(종목.G이름(), "1Q "),
		strings.HasPrefix(종목.G이름(), "ACE "),
		strings.HasPrefix(종목.G이름(), "BNK "),
		strings.HasPrefix(종목.G이름(), "DAISHIN "),
		strings.HasPrefix(종목.G이름(), "DS "),
		strings.HasPrefix(종목.G이름(), "FOCUS "),
		strings.HasPrefix(종목.G이름(), "HANARO "),
		strings.HasPrefix(종목.G이름(), "HK "),
		strings.HasPrefix(종목.G이름(), "IBK "),
		strings.HasPrefix(종목.G이름(), "KB "),
		strings.HasPrefix(종목.G이름(), "KCGI "),
		strings.HasPrefix(종목.G이름(), "KIWOOM "),
		strings.HasPrefix(종목.G이름(), "KoAct "),
		strings.HasPrefix(종목.G이름(), "MIDAS "),
		strings.HasPrefix(종목.G이름(), "N2 "),
		strings.HasPrefix(종목.G이름(), "PLUS "),
		strings.HasPrefix(종목.G이름(), "RISE "),
		strings.HasPrefix(종목.G이름(), "SOL "),
		strings.HasPrefix(종목.G이름(), "TIME "),
		strings.HasPrefix(종목.G이름(), "TREX "),
		strings.HasPrefix(종목.G이름(), "TRUSTON "),
		strings.HasPrefix(종목.G이름(), "UNICORN "),
		strings.HasPrefix(종목.G이름(), "WON "),
		strings.HasPrefix(종목.G이름(), "대신 "),
		strings.HasPrefix(종목.G이름(), "더제이 "),
		strings.HasPrefix(종목.G이름(), "삼성 "),
		strings.HasPrefix(종목.G이름(), "파워 "),
		strings.HasPrefix(종목.G이름(), "마이티 "),
		strings.HasPrefix(종목.G이름(), "메리츠 "),
		strings.HasPrefix(종목.G이름(), "미래에셋 "),
		strings.HasPrefix(종목.G이름(), "아이엠에셋 "),
		strings.HasPrefix(종목.G이름(), "에셋플러스 "),
		strings.HasPrefix(종목.G이름(), "키움 "),
		strings.HasPrefix(종목.G이름(), "신한 "),
		strings.HasPrefix(종목.G이름(), "하나 "),
		strings.HasPrefix(종목.G이름(), "한투 "):
		return true
	default:
		return false
	}
}

// F채권_종목_여부 : 채권 종목 코드 접두어 판정. 채권은 "B"/"D" 접두로 시작하므로 두 접두어를 모두 채권으로 인식한다.
func F채권_종목_여부(종목_코드 string) bool {
	return strings.HasPrefix(종목_코드, "B") || strings.HasPrefix(종목_코드, "D")
}

func F레버리지_종목_여부(종목코드 string) bool {
	if !ETF_ETN_종목_여부(종목코드) {
		return false
	} else if 종목, 에러 := F종목by코드(종목코드); 에러 != nil {
		return false
	} else {
		return strings.Contains(종목.G이름(), "레버")
	}
}

// v지주회사_종목_코드 : 종목명에 '홀딩스'/'지주'가 없어 이름으로 지주회사 여부를 판단할 수 없는 종목.
// 'F지주회사_종목_여부'는 아래 목록에 없는 종목도 종목명(홀딩스/지주 접미사)으로 자동 판별하므로,
// 이 목록은 접미사가 붙지 않은 특수 지주회사와 그 우선주만 담는다.
var v지주회사_종목_코드 = map[string]struct{}{
	"000150": {}, // 두산
	"000155": {}, // 두산우
	"000157": {}, // 두산2우B
	"000210": {}, // DL
	"000215": {}, // DL우
	"000240": {}, // 한국앤컴퍼니
	"000670": {}, // 영풍
	"000880": {}, // 한화
	"00088K": {}, // 한화3우B
	"001040": {}, // CJ
	"001045": {}, // CJ우
	"002020": {}, // 코오롱
	"002025": {}, // 코오롱우
	"002030": {}, // 아세아
	"003090": {}, // 대웅
	"003550": {}, // LG
	"003555": {}, // LG우
	"004360": {}, // 세방
	"004365": {}, // 세방우
	"004800": {}, // 효성
	"004840": {}, // DRB동일
	"005720": {}, // 넥센
	"005725": {}, // 넥센우
	"006120": {}, // SK디스커버리
	"006125": {}, // SK디스커버리우
	"006260": {}, // LS
	"007540": {}, // 샘표
	"007860": {}, // 서연 (사업지주 : 서연이화 등 지배)
	"008060": {}, // 대덕 (사업지주 : 대덕전자 등 지배)
	"00806K": {}, // 대덕1우
	"008930": {}, // 한미사이언스
	"012030": {}, // DB
	"012320": {}, // 경동인베스트
	"012630": {}, // HDC
	"013570": {}, // 디와이 (사업지주 : 구 동양기전, 디와이파워 등 지배)
	"016880": {}, // 웅진
	"017810": {}, // 풀무원
	"026960": {}, // 동서
	"027410": {}, // BGF
	"028260": {}, // 삼성물산
	"02826K": {}, // 삼성물산우B
	"034310": {}, // NICE
	"034730": {}, // SK
	"03473K": {}, // SK우
	"035610": {}, // 솔본
	"036420": {}, // 콘텐트리중앙
	"044820": {}, // 코스맥스비티아이
	"077360": {}, // 덕산하이메탈 (사업형 지주 : 덕산넵코어스 등 지배)
	"078930": {}, // GS
	"078935": {}, // GS우
	"084110": {}, // 휴온스글로벌
	"086520": {}, // 에코프로
	"088390": {}, // 이녹스 (사업지주 : 구 이녹스첨단소재 분할, 알톤 등 지배)
	"095570": {}, // AJ네트웍스 (사업지주 : AJ토탈 등 지배)
	"102260": {}, // 동성케미컬 (사업지주 : 구 동성코퍼레이션)
	"105560": {}, // KB금융 (금융지주)
	"180640": {}, // 한진칼
	"18064K": {}, // 한진칼우
	"229640": {}, // LS에코에너지
	"241560": {}, // 두산밥캣
	"241590": {}, // 화승엔터프리즈
	"267250": {}, // HD현대 (구 현대중공업지주)
	"900070": {}, // 글로벌에스엠 (해외 역외 지주)
	"900260": {}, // 로스웰 (해외 역외 지주)
	"900270": {}, // 헝셩그룹 (해외 역외 지주)
	"900300": {}, // 오가닉티코스메틱 (해외 역외 지주)
	"900340": {}, // 윙입푸드 (해외 역외 지주)
}

// F지주회사_종목_여부 : 종목이 지주회사인지 여부.
// (우선주 접미사를 제외) 종목명이 '홀딩스'/'지주'로 끝나는 여부와 'v지주회사_종목_코드' 목록으로 판별.
// 신규 지주회사 발생, 이름 붙은 지주회사의 사명 변경(접미 소실) 시 목록을 갱신해야 한다.
func F지주회사_종목_여부(종목코드 string) bool {
	종목코드 = trade.F종목코드_보정(종목코드)

	if ETF_ETN_종목_여부(종목코드) {
		return false
	} else if _, 존재함 := v지주회사_종목_코드[종목코드]; 존재함 {
		return true
	} else if 종목명, 에러 := F종목명by코드(종목코드); 에러 != nil {
		return false
	} else {
		종목명 = f종목명_우선주_접미_제거(종목명)

		return strings.HasSuffix(종목명, "홀딩스") ||
			strings.HasSuffix(종목명, "지주")
	}
}

// r우선주_접미 : 우선주 종목명 접미(…우, …1우, …2우B 등).
var r우선주_접미 = regexp.MustCompile(`[0-9]?우[A-Z]?$`)

// v금융사_종목_코드 : 종목명 키워드로 금융사 여부를 자동 판별할 수 없는(금융 키워드가 없는) 금융사 종목.
// 'F금융사_종목_여부'는 아래 목록에 없는 종목도 종목명 키워드(은행/증권/카드/생명/보험/금융/캐피탈 등)로
// 자동 판별하므로, 이 목록은 키워드가 없는 금융사만 담는다(창업투자회사등).
// 신규 상장/상장 폐지 시 소스 대신 이 목록만 수정하면 된다.
var v금융사_종목_코드 = map[string]struct{}{
	"001450": {}, // 현대해상 (이름에 '화재' 키워드 없음)
	"055550": {}, // 신한지주 (이름에 '금융' 키워드 없음)
	"279570": {}, // 케이뱅크 ('뱅크'는 인포뱅크/포스뱅크/뱅크웨어글로벌 등 IT 사를 오분류하므로 키워드로 사용하지 않음)
	"323410": {}, // 카카오뱅크 ( 케이뱅크 항목과 동일)
	"012320": {}, // 경동인베스트 (투자회사)
	"012700": {}, // 리드코프 (핀테크)
	"003690": {}, // 코리안리
	"244920": {}, // 에이플러스에셋
	"038540": {}, // 상상인
	"377300": {}, // 카카오페이
	"019550": {}, // SBI인베스트먼트
	"019570": {}, // GMI벤처
	"021080": {}, // 에이티넘인베스트
	"026890": {}, // 스틱인베스트먼트
	"027360": {}, // 아주IB투자
	"027830": {}, // 대성창투
	"041190": {}, // 우리기술투자
	"100790": {}, // 미래에셋벤처투자
	"241520": {}, // DSC인베스트먼트
	"246690": {}, // TS인베스트먼트
	"277070": {}, // 린드먼아시아
	"289080": {}, // SV인베스트먼트
	"307930": {}, // 컴퍼니케이
	"309960": {}, // LB인베스트먼트
	"330730": {}, // 스톤브릿지벤처스
	"440290": {}, // HB인베스트먼트
	"452300": {}, // 캡스톤파트너스
}

// f종목명_우선주_접미_제거 : 우선주 접미(…우, …1우, …2우B)를 제거한 본 종목명 반환.
// '한화투자증권우' 같은 우선주는 이름이 '우'로 끝나서 접미 키워드 대조 전에 접미를 제거한다.
func f종목명_우선주_접미_제거(종목명 string) string {
	return r우선주_접미.ReplaceAllString(종목명, "")
}

// F금융사_종목_여부 : 종목이 금융사(은행/증권/보험/카드/캐피탈/창업투자 등)인지 여부.
// 종목명 키워드(은행/증권/카드/생명/보험/손해/화재/저축/금융/캐피탈)가 있으면 이름으로 자동 판별하고,
// 키워드가 없는 특수 금융사(창업투자회사 등)는 v금융사_종목_코드 목록으로 판별한다.
// '뱅크' 이름 은행(케이뱅크/카카오뱅크)도 v금융사_종목_코드 목록으로 판별한다
// ('뱅크' 키워드는 인포뱅크/포스뱅크/뱅크웨어글로벌 같은 IT 사를 금융사로 오분류함).
// 우선주는 접미(1우·2우B 등)를 제거한 본 종목명으로 대조한다.
// 종목명 접두 매칭(예: "하나")은 "하나마이크론" 같은 비금융사를 금융사로 오분류하므로 사용하지 않는다.
// 편입/분리 시 목록 수정으로 대응하며, 종목코드는 F종목코드_보정으로 정규화한다.
func F금융사_종목_여부(종목코드 string) bool {
	종목코드 = trade.F종목코드_보정(종목코드)

	if ETF_ETN_종목_여부(종목코드) {
		return false
	} else if _, 존재함 := v금융사_종목_코드[종목코드]; 존재함 {
		return true
	} else if 종목명, 에러 := F종목명by코드(종목코드); 에러 != nil {
		return false
	} else {
		종목명 = f종목명_우선주_접미_제거(종목명)

		return strings.Contains(종목명, "금융") ||
			strings.HasSuffix(종목명, "은행") ||
			strings.Contains(종목명, "저축") ||
			strings.HasSuffix(종목명, "증권") ||
			strings.HasSuffix(종목명, "카드") ||
			strings.Contains(종목명, "보험") ||
			strings.HasSuffix(종목명, "생명") ||
			strings.Contains(종목명, "손해") ||
			strings.Contains(종목명, "화재") ||
			strings.Contains(종목명, "캐피탈")
	}
}

// F특수_종목_여부 : 주식 아닌 특수 종목 여부.
// T8436 증권그룹(예탁증서/리츠/스팩/펀드/미분류 등)과 종목명으로 판별한다.
func F특수_종목_여부(종목코드 string) bool {
	종목코드 = trade.F종목코드_보정(종목코드)

	if 정보 := f종목_정보(); 정보 != nil {
		if _, 존재함 := 정보.M특수_맵[종목코드]; 존재함 {
			return true
		}
	}

	종목명, 에러 := F종목명by코드(종목코드)
	if 에러 != nil {
		return false
	}

	필터된_종목명 := f종목명_우선주_접미_제거(종목명)

	switch {
	// 키워드 대조는 본 종목명으로 수행한다.
	case strings.Contains(필터된_종목명, "리츠"),
		strings.Contains(필터된_종목명, "스팩"),
		strings.Contains(필터된_종목명, "SPAC"),
		strings.Contains(필터된_종목명, "하이골드"),
		strings.Contains(필터된_종목명, "1호"),
		strings.Contains(필터된_종목명, "2호"),
		strings.Contains(필터된_종목명, "3호"),
		strings.Contains(필터된_종목명, "4호"),
		strings.Contains(필터된_종목명, "5호"),
		strings.Contains(필터된_종목명, "6호"),
		strings.Contains(필터된_종목명, "7호"),
		strings.Contains(필터된_종목명, "8호"),
		strings.Contains(필터된_종목명, "9호"),
		strings.Contains(필터된_종목명, "10호"),
		strings.Contains(필터된_종목명, "전환"):
		return true

	// 접미 대조는 원본 종목명으로 수행한다. (우선주 접미가 판별 신호)
	case strings.HasSuffix(종목명, "우"),
		strings.HasSuffix(종목명, "B"),
		strings.HasSuffix(종목명, "C"),
		strings.HasSuffix(종목명, "1"),
		strings.HasSuffix(종목명, "2"),
		strings.HasSuffix(종목명, "3"),
		strings.HasSuffix(종목명, "4"),
		strings.HasSuffix(종목명, "5"),
		strings.HasSuffix(종목명, "6"),
		strings.HasSuffix(종목명, "7"),
		strings.HasSuffix(종목명, "8"),
		strings.HasSuffix(종목명, "9"):
		return true
	}

	return false
}

func F주식_종목_여부(종목코드 string) bool {
	return F종목코드_존재함(종목코드) &&
		!ETF_ETN_종목_여부(종목코드) &&
		!F특수_종목_여부(종목코드) &&
		!F채권_종목_여부(종목코드) &&
		!strings.HasPrefix(종목코드, "J")
}

func F호가_단위by종목코드(종목코드 string) (값 int64, 에러 error) {
	defer lb.S예외처리{M에러: &에러, M에러_실행: func() { 값 = 0 }}.S실행()

	종목 := lb.F확인2(F종목by코드(종목코드))

	return F호가_단위by종목(종목)
}

func F호가_단위by종목(종목 *lb.S종목) (값 int64, 에러 error) {
	defer lb.S예외처리{M에러: &에러, M에러_실행: func() { 값 = 0 }}.S실행()

	// 오류 발생 예방을 위해서 상한가 기준으로 호가 단위 산출.

	if ETF_ETN_종목_여부(종목.G코드()) {
		return f호가_단위_ETF_ETN(종목.G상한가()), nil
	}

	return f호가_단위_개별_종목(종목.G상한가()), nil
}

func f호가_단위_개별_종목(기준가 int64) int64 {
	// 경계값 처리 규정이 불명확하므로, 문제 발생 가능성을 차단하기 위해서 보수적으로 높게 잡음.

	switch {
	case 기준가 < 2000:
		return 1
	case 기준가 < 5000:
		return 5
	case 기준가 < 20_000:
		return 10
	case 기준가 < 50_000:
		return 50
	case 기준가 < 200_000:
		return 100
	case 기준가 < 500_000:
		return 500
	default:
		return 1000
	}
}

func f호가_단위_ETF_ETN(기준가 int64) int64 {
	// 경계값 처리 규정이 불명확하므로, 문제 발생 가능성을 차단하기 위해서 보수적으로 높게 잡음.

	switch {
	case 기준가 < 2000:
		return 1
	default:
		return 5
	}
}

// F호가_필터 : '호가_단위'에 맞게 잘못된 호가를 수정.
func F호가_필터(종목코드 string, 호가 int64) int64 {
	if 호가 <= 0 {
		return 0
	} else if 호가_단위, 에러 := F호가_단위by종목코드(종목코드); 에러 == nil && 호가_단위 > 0 {
		// '호가 % 호가_단위 != 0'이면 주문 에러 발생하므로, 잘못된 호가를 강제 보정.
		return 호가 / 호가_단위 * 호가_단위
	}

	return 호가
}

func F금일_한국증시_개장() bool {
	return F당일().Equal(lb.F금일())
}
