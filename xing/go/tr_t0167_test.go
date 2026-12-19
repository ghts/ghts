package xing

import (
	"testing"
	"time"

	lb "github.com/ghts/ghts/lib"
	"github.com/ghts/ghts/lib/test_helper"
)

func TestT0167_시각_조회(t *testing.T) {
	시각, 에러 := (<-TrT0167_시각_조회()).G값()
	th.F테스트_에러없음(t, 에러)
	th.F테스트_같음(t, 시각.Year(), time.Now().Year())
	th.F테스트_같음(t, 시각.Month(), time.Now().Month())
	th.F테스트_같음(t, 시각.Day(), time.Now().Day())

	지금 := time.Now()
	차이 := 시각.Sub(지금)
	th.F테스트_참임(t, 차이 > (-1*lb.P1시간) && 차이 < lb.P1시간, 시각, 지금)
}
