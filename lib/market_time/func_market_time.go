package market_time

import (
	"time"

	lb "github.com/ghts/ghts/lib"
)

func F한국증시_정규_거래_시간임() bool {
	return f한국증시_거래시간_도우미(9, 0, 15, 20)
}

func F한국증시_동시호가_시간임() bool {
	return F한국증시_장전_동시호가_시간임() || F한국증시_장후_동시호가_시간임()
}

func F한국증시_장전_시간외_종가매매_시간임() bool {
	return f한국증시_거래시간_도우미(8, 30, 8, 40)
}

func F한국증시_장전_동시호가_시간임() bool {
	return f한국증시_거래시간_도우미(8, 40, 9, 0)
}

func F한국증시_장후_동시호가_시간임() bool {
	return f한국증시_거래시간_도우미(15, 20, 15, 30)
}

func F한국증시_장후_대기시간임() bool {
	return f한국증시_거래시간_도우미(15, 30, 15, 40)
}

func F한국증시_장후_시간외_종가매매_시간임() bool {
	return f한국증시_거래시간_도우미(15, 40, 16, 0)
}

// F한국증시_애프터_마켓_시간임 : 개별 주식 종목 매매만 가능하고, ETF/ETN 매매 불가.
func F한국증시_애프터_마켓_시간임() bool {
	return f한국증시_거래시간_도우미(16, 0, 20, 0)
}

func F한국증시_ETF_LP_의무_호가제출_시간임() bool {
	// 규정상 9시 5분부터 LP 호가 제출이 시작되지만,
	// 9시 10분이 지나서도 NAV에서 벗어나 심하게 출렁이는 사례가 있으므로, 안전하게 9시 20분부터 시작하는 것으로 설정함.

	return f한국증시_거래시간_도우미(9, 20, 15, 20)
}

func F한국증시_폐장_시간임() bool {
	지금 := time.Now()
	_08시30분 := F금일_보정_시각(8, 30, 0)
	_20시 := F금일_보정_시각(20, 0, 0)

	return 지금.Before(_08시30분) || 지금.After(_20시)
}

func f한국증시_거래시간_도우미(시작_시간, 시작_분, 종료_시간, 종료_분 int) bool {
	지금 := time.Now()
	시작_시각 := F금일_보정_시각(시작_시간, 시작_분, 0)
	종료_시각 := F금일_보정_시각(종료_시간, 종료_분, 0)

	return 지금.After(시작_시각) && 지금.Before(종료_시각)
}

func F대기_한국_시각(시, 분, 초 int) (공통_종료 bool) {
	목표_시각 := F금일_보정_시각(시, 분, 초)

	select {
	case <-lb.Ch공통_종료():
		return true
	case <-time.After(목표_시각.Sub(lb.F지금())):
		return false
	}
}

func F금일_보정_시각(시, 분, 초 int) time.Time {
	return lb.F금일().Add(f임시_지연_시간() + time.Duration(시)*lb.P1시간 + time.Duration(분)*lb.P1분 + time.Duration(초)*lb.P1초)
}

// f임시_지연_시간 : 수능 등 개장 지연 이벤트 대응 용도
func f임시_지연_시간() time.Duration {
	if 지금 := time.Now(); 지금.Year() == 2026 && 지금.Month() == time.November && 지금.Day() == 19 {
		return lb.P1시간 // 수능으로 인한 개장 1시간 순연.
	} else {
		return 0
	}
}
