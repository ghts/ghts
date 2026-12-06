package xing

import (
	"math"
	"strings"
	"testing"

	lb "github.com/ghts/ghts/lib"
	"github.com/ghts/ghts/lib/test_helper"
	"github.com/ghts/ghts/xing/base"
)

func TestT1410_초저유동성_종목(t *testing.T) {
	시장_구분 := lb.P시장구분_전체
	종목_구분_모음 := []xt.T초저유동성_질의_구분{xt.P초저유동성, xt.P저PBR}

	for _, 종목_구분 := range 종목_구분_모음 {
		값_모음, 에러 := TrT1410_초저유동성_조회(시장_구분, 종목_구분)
		th.F테스트_에러없음(t, 에러)

		for _, 값 := range 값_모음 {
			th.F테스트_참임(t, F종목코드_존재함(값.M종목코드), 값.M종목코드, 값.M종목명)
			th.F테스트_다름(t, 값.M종목명, "")

			종목, 에러 := F종목by코드(값.M종목코드)
			th.F테스트_에러없음(t, 에러)
			th.F테스트_참임(t, strings.Contains(값.M종목명, 종목.G이름()) ||
				strings.Contains(종목.G이름(), 값.M종목명),
				종목.G이름(), 값.M종목명)

			th.F테스트_참임(t, 값.M현재가 >= 0)
			th.F테스트_에러없음(t, 값.M전일대비구분.G검사())
			th.F테스트_같음(t, 값.M전일대비_등락폭, 값.M전일대비구분.G부호보정_정수64(값.M전일대비_등락폭))
			th.F테스트_같음(t, 값.M전일대비_등락율, 값.M전일대비구분.G부호보정_실수64(값.M전일대비_등락율))

			// 알려진 서버 측 이상 : 일부 하락 초저유동성 종목에서 거래량 자리에 등락율의 반올림 정수값
			// (음수)이 전송된다. ghts/doc/코드_리뷰_결과.md 인지·보류 항목 참조.
			// 알려진 패턴의 음수 거래량은 허용하고, 그 외 음수 거래량은 서버 측 결함 수정 전까지 실패로 남는다.
			거래량_유효_여부 := 값.M거래량 >= 0 ||
				int64(math.Round(math.Abs(값.M전일대비_등락율))) == -값.M거래량
			th.F테스트_참임(t, 거래량_유효_여부, 값.M종목코드, 값.M종목명, 값.M거래량)
		}
	}
}
