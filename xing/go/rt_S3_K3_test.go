package xing

import (
	"testing"

	lb "github.com/ghts/ghts/lib"
	mt "github.com/ghts/ghts/lib/market_time"
	"github.com/ghts/ghts/lib/nanomsg"
	"github.com/ghts/ghts/lib/test_helper"
	xt "github.com/ghts/ghts/xing/base"
)

func TestF체결_실시간_정보(t *testing.T) {
	if !F당일().Equal(lb.F금일()) || !mt.F한국증시_정규_거래_시간임() {
		t.Skip()
	}

	const 종목코드_코스피 = "005930" // 삼성전자
	const 종목코드_코스닥 = "058470" // 리노공업
	const 종목코드_ETF = "069500" // KODEX 200

	종목_코스피, 에러 := F종목by코드(종목코드_코스피)
	th.F테스트_에러없음(t, 에러)
	th.F테스트_같음(t, 종목_코스피.G시장구분(), lb.P시장구분_코스피)

	종목_코스닥, 에러 := F종목by코드(종목코드_코스닥)
	th.F테스트_에러없음(t, 에러)
	th.F테스트_같음(t, 종목_코스닥.G시장구분(), lb.P시장구분_코스닥)

	종목_ETF, 에러 := F종목by코드(종목코드_ETF)
	th.F테스트_에러없음(t, 에러)
	th.F테스트_같음(t, 종목_ETF.G시장구분(), lb.P시장구분_ETF)

	소켓SUB_실시간 := lb.F확인2(nano.NewNano소켓SUB(xt.F주소_실시간()))
	th.F테스트_에러없음(t, F체결_실시간_정보_구독(종목코드_코스피))
	th.F테스트_에러없음(t, F체결_실시간_정보_구독(종목코드_코스닥))
	th.F테스트_에러없음(t, F체결_실시간_정보_구독(종목코드_ETF))

	var 코스피_수신, 코스닥_수신, ETF_수신 bool

	defer func() {
		// 수신 루프에서 이미 해지한 종목을 제외하고, 미수신 종목만 보완 해지한다.
		if !코스피_수신 {
			th.F테스트_에러없음(t, F체결_실시간_정보_해지(종목코드_코스피))
		}
		if !코스닥_수신 {
			th.F테스트_에러없음(t, F체결_실시간_정보_해지(종목코드_코스닥))
		}
		if !ETF_수신 {
			th.F테스트_에러없음(t, F체결_실시간_정보_해지(종목코드_ETF))
		}
	}()

	// 실시간 정보 수신 확인
	for range 1000 {
		바이트_변환_모음, 에러 := 소켓SUB_실시간.G수신()
		th.F테스트_에러없음(t, 에러)

		i실시간_정보 := lb.F확인2(바이트_변환_모음.S해석기(xt.F바이트_변환값_해석).G해석값(0))
		var 값 *xt.S체결

		switch 체결값 := i실시간_정보.(type) {
		case *xt.S코스피_체결:
			값 = (*xt.S체결)(체결값)
		case *xt.S코스닥_체결:
			값 = (*xt.S체결)(체결값)
		default:
			continue
		}

		switch 값.M종목코드 {
		case 종목코드_코스피:
			코스피_수신 = true
			th.F테스트_에러없음(t, F체결_실시간_정보_해지(종목코드_코스피))
		case 종목코드_코스닥:
			코스닥_수신 = true
			th.F테스트_에러없음(t, F체결_실시간_정보_해지(종목코드_코스닥))
		case 종목코드_ETF:
			ETF_수신 = true
			th.F테스트_에러없음(t, F체결_실시간_정보_해지(종목코드_ETF))
		}

		th.F테스트_같음(t, 값.M전일대비구분, xt.P구분_상한, xt.P구분_상승, xt.P구분_보합, xt.P구분_하한, xt.P구분_하락)
		th.F테스트_참임(t, 값.M현재가 > 0)
		th.F테스트_참임(t, 값.M시가 > 0)
		th.F테스트_참임(t, 값.M고가 >= 값.M시가)
		th.F테스트_참임(t, 값.M고가 >= 값.M현재가)
		th.F테스트_참임(t, 값.M고가 >= 값.M가중평균가)
		th.F테스트_참임(t, 값.M저가 <= 값.M시가)
		th.F테스트_참임(t, 값.M저가 <= 값.M현재가)
		th.F테스트_참임(t, 값.M저가 <= 값.M가중평균가)
		th.F테스트_참임(t, 값.M체결량 > 0)
		th.F테스트_참임(t, 값.M누적거래량 >= 값.M체결량)
		th.F테스트_참임(t, 값.M누적거래대금 > 0)
		th.F테스트_참임(t, 값.M매도호가 > 값.M매수호가 || 값.M매도호가 == 0)
		th.F테스트_같음(t, 값.M거래소_구분, xt.P거래소_KRX, xt.P거래소_NXT, xt.P거래소_통합)

		if 코스피_수신 && 코스닥_수신 && ETF_수신 {
			return
		}
	}

	t.FailNow()
}
