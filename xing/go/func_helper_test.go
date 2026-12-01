package xing

import (
	"testing"

	lb "github.com/ghts/ghts/lib"
	"github.com/ghts/ghts/lib/test_helper"
)

func TestF접속됨(t *testing.T) {
	접속됨, 에러 := F접속됨()
	th.F테스트_에러없음(t, 에러)
	th.F테스트_참임(t, 접속됨)
}

func TestF계좌번호_모음(t *testing.T) {
	계좌번호_모음, 에러 := F계좌번호_모음()

	th.F테스트_에러없음(t, 에러)
	th.F테스트_참임(t, len(계좌번호_모음) > 0)

	for _, 계좌번호 := range 계좌번호_모음 {
		th.F테스트_참임(t, len(계좌번호) > 0)
	}
}

func TestF영업일_기준_전일_당일(t *testing.T) {
	전일 := F전일()
	당일 := F당일()

	기준일 := lb.F금일()
	for lb.F주말_여부(기준일) || lb.F공휴일_여부(기준일) {
		기준일 = 기준일.AddDate(0, 0, -1)
	}

	th.F테스트_거짓임(t, 전일.IsZero())
	th.F테스트_거짓임(t, 당일.IsZero())
	th.F테스트_참임(t, 전일.After(기준일.AddDate(0, 0, -8)))
	th.F테스트_참임(t, 당일.After(전일))
	th.F테스트_참임(t, 당일.Before(기준일.AddDate(0, 0, 1)))
	th.F테스트_같음(t, 전일.Hour(), 0)
	th.F테스트_같음(t, 전일.Minute(), 0)
	th.F테스트_같음(t, 전일.Second(), 0)
	th.F테스트_같음(t, 전일.Nanosecond(), 0)
	th.F테스트_같음(t, 당일.Hour(), 0)
	th.F테스트_같음(t, 당일.Minute(), 0)
	th.F테스트_같음(t, 당일.Second(), 0)
	th.F테스트_같음(t, 당일.Nanosecond(), 0)
}

// f최소_호가_0_제외 : 0(호가 없음)을 제외한 호가 중 가장 작은 호가를 반환한다.
func f최소_호가_0_제외(호가_모음 []int64) (값 int64, 존재함 bool) {
	for _, 호가 := range 호가_모음 {
		if 호가 == 0 {
			continue
		} else if !존재함 || 호가 < 값 {
			값 = 호가
			존재함 = true
		}
	}

	return
}

// f최대_호가_모음_0_제외 : 0(호가 없음)을 제외한 호가 중 가장 큰 호가를 반환한다.
func f최대_호가_모음_0_제외(호가_모음 []int64) (값 int64, 존재함 bool) {
	for _, 호가 := range 호가_모음 {
		if 호가 == 0 {
			continue
		} else if !존재함 || 호가 > 값 {
			값 = 호가
			존재함 = true
		}
	}

	return
}
