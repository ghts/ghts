package xing

import (
	"testing"
	"time"

	lb "github.com/ghts/ghts/lib"
	"github.com/ghts/ghts/lib/test_helper"
	xt "github.com/ghts/ghts/xing/base"
)

func TestT8410_현물_차트_일주월년(t *testing.T) {
	const 종목코드 = "069500" // KODEX 200
	var 이전_일자 time.Time

	종료일 := F당일()
	시작일 := 종료일.AddDate(-1, 0, 0)

	값_모음, 에러 := TrT8410_현물_차트_일주월년(종목코드, 시작일, 종료일, xt.P일주월_일, false, 2300)
	th.F테스트_에러없음(t, 에러)

	for _, 값 := range 값_모음 {
		th.F테스트_참임(t, 값.M일자.After(이전_일자) || 값.M일자.Equal(이전_일자))
		th.F테스트_참임(t, 값.M일자.Equal(시작일) || 값.M일자.After(시작일), 값.M일자, 시작일)
		이전_일자 = 값.M일자

		F테스트_현물_차트_일주월_응답_반복값_t8410(t, 값, 종목코드)
	}
}

func F테스트_현물_차트_일주월_응답_반복값_t8410(t *testing.T, 값 *xt.T8410_현물_차트_일주월년_응답_반복값, 종목코드 string) {
	th.F테스트_같음(t, 값.M종목코드, 종목코드)
	th.F테스트_참임(t, 값.M일자.Equal(lb.F금일()) || 값.M일자.Before(lb.F금일()))
	th.F테스트_참임(t, 값.M고가 >= 값.M시가)
	th.F테스트_참임(t, 값.M고가 >= 값.M종가)
	th.F테스트_참임(t, 값.M저가 <= 값.M시가)
	th.F테스트_참임(t, 값.M저가 <= 값.M종가)
	th.F테스트_참임(t, 값.M거래량 >= 0, 값.M종목코드, 값.M일자, 값.M거래량)
	th.F테스트_참임(t, 값.M거래대금_백만 >= 0, 값.M일자, 값.M거래량, 값.M거래대금_백만)
}
