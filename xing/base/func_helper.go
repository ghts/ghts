package xt

import (
	"bytes"
	"encoding/binary"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"

	lb "github.com/ghts/ghts/lib"
)

func F전일_당일_설정(전일값, 당일값 time.Time) {
	전일 = lb.New안전한_시각(전일값)
	당일 = lb.New안전한_시각(당일값)
}

// F당일 : 초기화 시 KRX TrT1305 최신 일봉 기준. 장 시작 전에 기동하면 금일 바가 없어 '직전 영업일'을 반환.
// 매일 아침 7시 10분경 Xing API 접속이 강제 종료 됨.
// 매일 아침 강제 재접속 때, 개장되기를 기다린 후 F전일_당일_설정()을 실행해서 올바른 당일 값이 설정되도록 할 것.
func F당일() time.Time {
	if 당일 == nil || 당일.G값().Equal(time.Time{}) {
		panic("Xing API가 초기화 되지 않았습니다.")
	}

	return 당일.G값()
}

func F전일() time.Time {
	if 전일 == nil || 전일.G값().Equal(time.Time{}) {
		panic("Xing API가 초기화 되지 않았습니다.")
	}

	return 전일.G값()
}

func f속성값_초기화(질의값 any) {
	값 := reflect.ValueOf(질의값).Elem()

	for i := range 값.NumField() {
		switch {
		case !strings.HasPrefix(값.Type().Field(i).Name, "X_"),
			값.Field(i).Kind() != reflect.Uint8,
			!값.Field(i).CanSet():
			continue
		}

		값.Field(i).SetUint(0x20)
	}
}

func F서버_구분() T서버_구분 {
	if 구분값, 에러 := lb.F2정수(os.Getenv(P환경변수_서버_구분)); 에러 != nil {
		return P서버_모름
	} else {
		return T서버_구분(구분값)
	}
}

func F서버_구분_설정(서버_구분 T서버_구분) {
	os.Setenv(P환경변수_서버_구분, strconv.Itoa(int(서버_구분)))
}

func F주소_DLL32() lb.T주소 {
	for {
		// 환경변수를 통하면 자동으로 자식 프로세스에 같은 값이 전달된다.
		if 주소, 에러 := lb.F2정수(os.Getenv(P환경변수_주소_TR)); 에러 != nil {
			F주소_설정()
		} else {
			return lb.T주소(주소)
		}
	}
}

func F주소_콜백() lb.T주소 {
	for {
		// 환경변수를 통하면 자동으로 자식 프로세스에 같은 값이 전달된다.
		if 주소, 에러 := lb.F2정수(os.Getenv(P환경변수_주소_콜백)); 에러 != nil {
			F주소_설정()
		} else {
			return lb.T주소(주소)
		}
	}
}

func F주소_실시간() lb.T주소 {
	for {
		// 환경변수를 통하면 자동으로 자식 프로세스에 같은 값이 전달된다.
		if 주소, 에러 := lb.F2정수(os.Getenv(P환경변수_주소_실시간)); 에러 != nil {
			F주소_설정()
		} else {
			return lb.T주소(주소)
		}
	}
}

func F주소_설정() {
	주소_설정_잠금.Lock()
	defer 주소_설정_잠금.Unlock()

	if 주소_설정_완료.G값() {
		return
	} else {
		defer 주소_설정_완료.S값(true)
	}

	for {
		임의_포트_번호 := lb.F임의_범위_이내_정수값(1025, 30000)
		주소_TR := lb.T주소(임의_포트_번호)
		주소_콜백 := lb.T주소(임의_포트_번호 + 1)
		주소_실시간 := lb.T주소(임의_포트_번호 + 2)

		if lb.F포트_닫힘_확인(주소_TR) &&
			lb.F포트_닫힘_확인(주소_콜백) &&
			lb.F포트_닫힘_확인(주소_실시간) {
			// 환경변수를 통하면 자동으로 자식 프로세스에 같은 값이 전달된다.
			os.Setenv(P환경변수_주소_TR, strconv.Itoa(int(주소_TR)))
			os.Setenv(P환경변수_주소_콜백, strconv.Itoa(int(주소_콜백)))
			os.Setenv(P환경변수_주소_실시간, strconv.Itoa(int(주소_실시간)))

			return
		}
	}
}

func F무시해야할_에러_메시지(에러_메시지 string) bool {
	return strings.Contains(에러_메시지, "주문이 접수 대기") ||
		strings.Contains(에러_메시지, "원주문번호를 잘못 입력") ||
		strings.Contains(에러_메시지, "취소 가능한 수량을 초과하였습니다.") ||
		strings.Contains(에러_메시지, "주문수량이 매매가능수량을 초과했습니다") ||
		strings.Contains(에러_메시지, "모의투자 정정주문이 완료 되었습니다.") ||
		strings.Contains(에러_메시지, "모의투자 취소주문이 완료 되었습니다.") ||
		strings.Contains(에러_메시지, "모의투자 조회할 내역(자료)이 없습니다.")
}

func F조건부_지정가_호가_적합성_에러_메시지(에러_메시지 string) bool {
	return strings.Contains(에러_메시지, "호가") &&
		strings.Contains(에러_메시지, "적합성") &&
		strings.Contains(에러_메시지, "조건부") &&
		strings.Contains(에러_메시지, "지정가")
}

// f반복값_집계: 반복값 바이너리 버퍼를 Go 자료형 슬라이스로 집계
func f반복값_집계[T입력, T결과 any](
	TR코드 string,
	버퍼 *bytes.Buffer,
	수량 int,
	new반복값 func(*T입력) *T결과,
) []*T결과 {
	g := new(T입력)
	결과_모음 := make([]*T결과, 0, 수량)

	읽기_폐기_수량 := 0
	파싱_폐기_수량 := 0
	for range 수량 {
		if binary.Read(버퍼, binary.BigEndian, g) != nil {
			읽기_폐기_수량++
			continue
		} else if 값 := new반복값(g); 값 != nil {
			결과_모음 = append(결과_모음, 값)
		} else {
			파싱_폐기_수량++
		}
	}

	if 읽기_폐기_수량 > 0 {
		lb.F에러_출력("%s 응답 : binary 읽기 실패로 %d행 폐기", TR코드, 읽기_폐기_수량)
	}

	if 파싱_폐기_수량 > 0 {
		lb.F에러_출력("%s 응답 : 파싱 실패로 %d행 폐기", TR코드, 파싱_폐기_수량)
	}
	return 결과_모음
}
