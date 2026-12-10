package lib

import (
	"context"
	"encoding/csv"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/dromara/carbon/v2"
	"golang.org/x/exp/constraints"
)

func nan제거[T T숫자](값_모음 []T) []T {
	var 필터된_값_모음 []T

	switch 모음 := any(값_모음).(type) {
	case []float32:
		필터된_값_모음 = make([]T, 0, len(모음))

		for _, 값 := range 모음 {
			if !math.IsNaN(float64(값)) { // NaN 제외
				필터된_값_모음 = append(필터된_값_모음, T(값))
			}
		}
	case []float64:
		필터된_값_모음 = make([]T, 0, len(모음))

		for _, 값 := range 모음 {
			if !math.IsNaN(값) { // NaN 제외
				필터된_값_모음 = append(필터된_값_모음, T(값))
			}
		}
	default:
		// 정수형: NaN 불가능 → 제거 루틴 생략
		필터된_값_모음 = slices.Clone(값_모음)
	}

	return 필터된_값_모음
}

// 값_모음에서 NaN을 제거하고 오름차순 정렬한 새 슬라이스를 반환한다.
// 정수형은 NaN이 발생할 수 없으므로 제거 루틴 없이 복사만 수행한다.
func f정렬_NaN_제거[T T숫자](값_모음 []T) []T {
	필터된_값_모음 := nan제거(값_모음)
	slices.Sort(필터된_값_모음)

	return 필터된_값_모음
}

func f2실수값_모음[T T숫자](값_모음 ...T) (실수값_모음 []float64) {
	필터된_값_모음 := nan제거(값_모음)
	실수값_모음 = make([]float64, len(필터된_값_모음))

	for i, 값 := range 필터된_값_모음 {
		실수값_모음[i] = float64(값)
	}

	return 실수값_모음
}

func F같음(값, 비교값 any) bool {
	switch 값.(type) {
	case *big.Int, int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
		return F2문자열(값) == F2문자열(비교값)
	case *big.Rat, *big.Float, float32, float64:
		실수값1, 에러1 := F2실수(값)
		실수값2, 에러2 := F2실수(비교값)

		if 에러1 != nil || 에러2 != nil {
			return false
		}

		return math.Abs(실수값1-실수값2) < 1e-6
	case time.Time:
		비교_시간값, ok := 비교값.(time.Time)
		if ok && 값.(time.Time).Equal(비교_시간값) {
			return true
		}
	}

	if F2문자열(값) == "<nil>" && F2문자열(비교값) == "<nil>" {
		return true
	} else if reflect.DeepEqual(값, 비교값) {
		return true
	}

	return false
}

func F합계[T T숫자](값_모음 ...T) T {
	합계 := T(0)

	for _, 값 := range 값_모음 {
		합계 += 값
	}

	return 합계
}

func F평균[T T숫자](값_모음 ...T) float64 {
	if len(값_모음) == 0 {
		panic(New에러("F평균 : 입력값이 없습니다."))
	}

	실수값_모음 := f2실수값_모음(값_모음...)

	if len(실수값_모음) == 0 {
		panic(New에러("F평균 : 유효한 값이 없습니다. (모두 NaN)"))
	}

	return F합계(실수값_모음...) / float64(len(실수값_모음))
}

// F윈저_평균 : 가장 작은 값과 가장 큰 값을 각각 제거_개수 개씩 제거한 뒤,
// 남은 값들의 평균을 반환한다(윈저 평균). 이상치가 평균에 미치는 영향을 최소화할 때 사용.
func F윈저_평균[T T숫자](값_모음 []T, 제거_개수 int) float64 {
	실수값_모음 := f2실수값_모음(값_모음...)
	slices.Sort(실수값_모음)

	if 제거_개수 < 0 {
		panic(New에러("F윈저_평균 : 제거_개수는 0 이상이어야 합니다. (%v)", 제거_개수))
	} else if len(실수값_모음) <= 2*제거_개수 {
		panic(New에러("F윈저_평균 : 유효한 값 수량이 너무 적습니다. (유효한 입력 %v개, 제거_개수 %v)", len(실수값_모음), 제거_개수))
	}

	남은_값_모음 := 실수값_모음[제거_개수 : len(실수값_모음)-제거_개수]

	return F합계(남은_값_모음...) / float64(len(남은_값_모음))
}

func F표준_편차[T T숫자](값_모음 ...T) (표준_편차 float64) {
	if len(값_모음) == 0 {
		panic(New에러("F표준_편차 : 입력값이 없습니다."))
	}

	_, 표준_편차 = F평균N표준편차(값_모음...)

	return 표준_편차
}

func F모집단_표준_편차[T T숫자](값_모음 ...T) (표준_편차 float64) {
	if len(값_모음) == 0 {
		panic(New에러("F모집단_표준_편차 : 입력값이 없습니다."))
	}

	_, 표준_편차 = F평균N모집단표준편차(값_모음...)

	return 표준_편차
}

// F평균N표준편차 : 평균과 표본 표준편차(분모 N-1, 베셀 보정)를 계산.
// 유한 데이터로 母 모집단의 분산을 추정할 때 사용(예: 수익률 계열 변동성 지표).
func F평균N표준편차[T T숫자](값_모음 ...T) (평균, 표준_편차 float64) {
	if len(값_모음) == 0 {
		panic(New에러("F평균N표준편차 : 입력값이 없습니다."))
	}

	실수값_모음 := f2실수값_모음(값_모음...)

	if len(실수값_모음) == 0 {
		panic(New에러("F평균N표준편차 : 유효한 값이 없습니다. (모두 NaN)"))
	}

	return f평균N표준편차(실수값_모음, true)
}

// F평균N모집단표준편차 : 평균과 모집단 표준편차(분모 N)를 계산.
// 데이터 자체가 분석 대상 전체일 때 사용(예: 볼린저 밴드).
func F평균N모집단표준편차[T T숫자](값_모음 ...T) (평균, 표준_편차 float64) {
	if len(값_모음) == 0 {
		panic(New에러("F평균N모집단표준편차 : 입력값이 없습니다."))
	}

	실수값_모음 := f2실수값_모음(값_모음...)

	if len(실수값_모음) == 0 {
		panic(New에러("F평균N모집단표준편차 : 유효한 값이 없습니다. (모두 NaN)"))
	}

	return f평균N표준편차(실수값_모음, false)
}

func f평균N표준편차(실수값_모음 []float64, 표본_보정 bool) (평균, 표준_편차 float64) {
	if len(실수값_모음) == 0 {
		panic(New에러("f평균N표준편차 : 입력값이 없습니다."))
	}

	평균 = F평균(실수값_모음...)
	분산 := 0.0

	for _, 값 := range 실수값_모음 {
		분산 += math.Pow(값-평균, 2)
	}

	분모 := F조건값(표본_보정, float64(len(실수값_모음)-1), float64(len(실수값_모음)))
	if 분모 == 0 {
		panic(New에러("f평균N표준편차 : 분모 0. %v, %v", 표본_보정, len(실수값_모음)))
	}

	표준_편차 = math.Sqrt(분산 / 분모)

	return 평균, 표준_편차
}

// NaN을 제외한 최대값을 반환한다.
func F최대값[T T숫자](값_모음 ...T) T {
	if len(값_모음) == 0 {
		panic(New에러("F최대값 : 입력값이 없습니다."))
	}

	정렬_모음 := f정렬_NaN_제거(값_모음)

	if len(정렬_모음) == 0 {
		panic(New에러("F최대값 : 유효한 값이 없습니다. (모두 NaN)"))
	}

	return 정렬_모음[len(정렬_모음)-1]
}

// 오름차순 정렬된 슬라이스에서 (차최대값, 차최소값)을 계산한다.
// 차최대값은 최대값보다 작은 값 중 가장 큰 값, 차최소값은 최소값보다 큰 값 중 가장 작은 값이다.
// 모든 값이 동일할 때만 각각 최대값·최소값과 같다.
func f차최대_차최소[T T숫자](정렬_모음 []T) (차최대값, 차최소값 T) {
	if len(정렬_모음) < 2 {
		panic(New에러("f차최대_차최소 : 입력값이 2개 미만입니다."))
	}

	최대값 := 정렬_모음[len(정렬_모음)-1]
	차최대값 = 최대값

	for i := len(정렬_모음) - 2; i >= 0; i-- {
		if 정렬_모음[i] < 최대값 {
			차최대값 = 정렬_모음[i]
			break
		}
	}

	최소값 := 정렬_모음[0]
	차최소값 = 최소값

	for i := 1; i < len(정렬_모음); i++ {
		if 정렬_모음[i] > 최소값 {
			차최소값 = 정렬_모음[i]
			break
		}
	}

	return 차최대값, 차최소값
}

// NaN을 제외한 차최대값을 반환한다. (최대값보다 작은 값 중 가장 큰 값)
func F차최대값[T T숫자](값_모음 ...T) T {
	if len(값_모음) < 2 {
		panic(New에러("F차최대값 : 입력값이 2개 미만입니다."))
	}

	정렬_모음 := f정렬_NaN_제거(값_모음)

	if len(정렬_모음) < 2 {
		panic(New에러("F차최대값 : 유효한 값이 2개 미만입니다. (NaN %d개 제외됨)", len(값_모음)-len(정렬_모음)))
	}

	차최대값, _ := f차최대_차최소(정렬_모음)

	return 차최대값
}

// NaN을 제외한 최소값을 반환한다.
func F최소값[T T숫자](값_모음 ...T) T {
	if len(값_모음) == 0 {
		panic(New에러("F최소값 : 입력값이 없습니다."))
	}

	정렬_모음 := f정렬_NaN_제거(값_모음)

	if len(정렬_모음) == 0 {
		panic(New에러("F최소값 : 유효한 값이 없습니다. (모두 NaN)"))
	}

	return 정렬_모음[0]
}

// NaN을 제외한 차최소값을 반환한다. (최소값보다 큰 값 중 가장 작은 값)
func F차최소값[T T숫자](값_모음 ...T) T {
	if len(값_모음) < 2 {
		panic(New에러("F차최소값 : 입력값이 2개 미만입니다."))
	}

	정렬_모음 := f정렬_NaN_제거(값_모음)

	if len(정렬_모음) < 2 {
		panic(New에러("F차최소값 : 유효한 값이 2개 미만입니다. (NaN %d개 제외됨)", len(값_모음)-len(정렬_모음)))
	}

	_, 차최소값 := f차최대_차최소(정렬_모음)

	return 차최소값
}

// NaN을 제외한 (최대값, 최소값)을 반환한다.
func F최대N최소[T T숫자](값_모음 ...T) (최대값, 최소값 T) {
	if len(값_모음) == 0 {
		panic(New에러("F최대N최소 : 입력값이 없습니다."))
	}

	정렬_모음 := f정렬_NaN_제거(값_모음)

	if len(정렬_모음) == 0 {
		panic(New에러("F최대N최소 : 유효한 값이 없습니다. (모두 NaN)"))
	}

	return 정렬_모음[len(정렬_모음)-1], 정렬_모음[0]
}

// NaN을 제외한 (차최대값, 차최소값)을 반환한다.
func F차최대N차최소[T T숫자](값_모음 ...T) (차최대값, 차최소값 T) {
	if len(값_모음) < 2 {
		panic(New에러("F차최대N차최소 : 입력값이 2개 미만입니다."))
	}

	정렬_모음 := f정렬_NaN_제거(값_모음)

	if len(정렬_모음) < 2 {
		panic(New에러("F차최대N차최소 : 유효한 값이 2개 미만입니다. (NaN %d개 제외됨)", len(값_모음)-len(정렬_모음)))
	}

	return f차최대_차최소(정렬_모음)
}

func F중간값[T T숫자](값_모음 ...T) T {
	if len(값_모음) == 0 {
		panic(New에러("F중간값 : 입력값이 없습니다."))
	}

	정렬_모음 := f정렬_NaN_제거(값_모음)

	if len(정렬_모음) == 0 {
		panic(New에러("F중간값 : 유효한 값이 없습니다. (모두 NaN)"))
	}

	if len(정렬_모음)%2 == 1 {
		return 정렬_모음[(len(정렬_모음)-1)/2]
	} else {
		값1 := 정렬_모음[len(정렬_모음)/2-1]
		값2 := 정렬_모음[len(정렬_모음)/2]

		return (값1 + 값2) / 2
	}
}

func F절대값[T T숫자](값 T) T {
	if 값 < 0 {
		// 부호 정수 최솟값(예: math.MinInt64)은 음수를 취하면 자기 자신으로 래핑되어
		// 절대값으로 표현할 수 없으므로 명시적으로 실패한다.
		F조건부_패닉(-값 == 값, "F절대값 : 입력값 %v 은(는) 정수 최솟값이라 절대값으로 표현할 수 없습니다.", 값)

		return -값
	}

	return 값
}

func F대기(기간 time.Duration) (공통_종료 bool) {
	select {
	case <-Ch공통_종료():
		return true
	case <-time.After(기간):
		return false
	}
}

func F대기_초[T constraints.Integer | constraints.Float](초 T) (공통_종료 bool) {
	select {
	case <-Ch공통_종료():
		return true
	case <-time.After(P1초 * time.Duration(초)):
		return false
	}
}

func F인터넷에_접속됨() bool {
	인터넷_접속_확인_잠금.Lock()
	defer 인터넷_접속_확인_잠금.Unlock()

	// 접속 확인된 지 5분 미만 경과 시 재확인 건너뜀.
	if 인터넷_접속_확인_시간.G값().After(F지금().Add(-5 * P1분)) {
		return true
	}

	URL모음 := []string{
		"https://finance.daum.net",
		"https://finance.naver.com",
		"https://finance.yahoo.com"}

	ch회신 := make(chan bool, len(URL모음))

	for _, url := range URL모음 {
		go f인터넷에_접속됨(ch회신, url)
	}

	ch타임아웃 := time.After(P10초)

	// 3개 URL이 전부 실패하면 타임아웃까지 기다리지 않고 즉시 false를 반환한다.
	실패_횟수 := 0

	for {
		select {
		case 접속_여부 := <-ch회신:
			if 접속_여부 {
				인터넷_접속_확인_시간.S값(F지금())
				return true
			} else if 실패_횟수++; 실패_횟수 == len(URL모음) {
				return false
			}
		case <-ch타임아웃:
			return false
		}
	}
}

func f인터넷에_접속됨(ch회신 chan<- bool, url string) {
	바이트_모음, 에러 := HTTP_GET(url)

	switch {
	case 에러 != nil:
		ch회신 <- false
		return
	case len(바이트_모음) == 0:
		ch회신 <- false
		return
	}

	ch회신 <- true
}

func F포트_열림_확인(주소 T주소) bool {
	return !F포트_닫힘_확인(주소)
}

func F포트_닫힘_확인(주소 T주소) bool {
	연결, 에러 := net.DialTimeout("tcp", 주소.G단축값(), P1초)

	switch {
	case 에러 != nil:
		if !f정상적_접속_실패(에러) {
			New에러with출력("접속 에러 발생 : '%v'", 에러)
		}
		return true
	case 연결 != nil:
		defer 연결.Close()
		return false
	default:
		panic(New에러("예상하지 못한 경우 : '%v' '%v'", 연결, 에러))
	}
}

// f정상적_접속_실패 — 포트가 닫혀 있어 dial이 실패한 "정상 상태"(타임아웃/연결 거부)인지 판정한다.
// 다른 원인(DNS 실패 등)의 에러는 false를 반환해 호출부 로그로 남긴다.
func f정상적_접속_실패(에러 error) bool {
	// 타임아웃 : Windows는 context.DeadlineExceeded, Unix 계열은 os.ErrDeadlineExceeded
	if errors.Is(에러, context.DeadlineExceeded) ||
		errors.Is(에러, os.ErrDeadlineExceeded) {
		return true
	}

	// 연결 거부: dial 에러 체인의 *os.SyscallError errno를 비교한다.
	// Windows의 syscall.ECONNREFUSED는 가상 errno라 실제 코드와 달라 WSAECONNREFUSED(10061)로 별도 비교해야 한다. (Go 1.26 실측 확인)
	var 시스템_에러 *os.SyscallError

	return errors.As(에러, &시스템_에러) &&
		(시스템_에러.Err == syscall.ECONNREFUSED || // Unix 계열
			시스템_에러.Err == syscall.Errno(10061)) // Windows: WSAECONNREFUSED
}

func F조건부_패닉(조건 bool, 포맷_문자열 string, 추가_매개변수 ...any) {
	if !조건 {
		return
	}

	panic(New에러(포맷_문자열, 추가_매개변수...))
}

func F조건부_실행(조건 bool, 함수 any, 추가_매개변수 ...any) {
	if 조건 {
		인수_모음 := make([]reflect.Value, len(추가_매개변수))

		for i, 매개변수 := range 추가_매개변수 {
			인수_모음[i] = reflect.ValueOf(매개변수)
		}

		reflect.ValueOf(함수).Call(인수_모음)
	}
}

func F조건값[T any](조건 bool, 참값, 거짓값 T) T {
	if 조건 {
		return 참값
	}

	return 거짓값
}

func F확인1(에러 error) {
	if 에러 != nil {
		panic(에러)
	}
}

func F확인2[T any](값 T, 에러 error) T {
	if 에러 != nil {
		panic(에러)
	}

	return 값
}

func F확인3[T1, T2 any](값1 T1, 값2 T2, 에러 error) (T1, T2) {
	if 에러 != nil {
		panic(에러)
	}

	return 값1, 값2
}

func F확인4[T1, T2, T3 any](값1 T1, 값2 T2, 값3 T3, 에러 error) (T1, T2, T3) {
	if 에러 != nil {
		panic(에러)
	}

	return 값1, 값2, 값3
}

func F확인5[T1, T2, T3, T4 any](값1 T1, 값2 T2, 값3 T3, 값4 T4, 에러 error) (T1, T2, T3, T4) {
	if 에러 != nil {
		panic(에러)
	}

	return 값1, 값2, 값3, 값4
}

func F정규식_검색(검색_대상 string, 정규식_문자열_모음 []string) (검색_결과 string) {
	defer S예외처리{M에러_실행: func() { 검색_결과 = "" }}.S실행()

	for _, 정규식_문자열 := range 정규식_문자열_모음 {
		정규식 := regexp.MustCompile(정규식_문자열)
		검색_결과 = 정규식.FindString(검색_대상)

		if 검색_결과 == "" {
			break
		}

		검색_대상 = 검색_결과
	}

	return 검색_결과
}

func F자료형(값 any) reflect.Type {
	return reflect.TypeOf(값)
}

func F자료형_문자열(값 any) string {
	if 자료형 := F자료형(값); 자료형 == nil {
		return F포맷된_문자열("%T", nil)
	} else {
		return 자료형.String()
	}
}

func F자료형_문자열_단순형(값 any) string {
	if 자료형 := F자료형(값); 자료형 == nil {
		return F포맷된_문자열("%T", nil)
	} else {
		자료형_문자열 := 자료형.String()
		시작_인덱스 := strings.Index(자료형_문자열, ".") + 1

		return 자료형_문자열[시작_인덱스:]
	}
}

func F종류(값 any) reflect.Kind {
	자료형 := F자료형(값)

	if 자료형 == nil {
		return reflect.Invalid
	}

	return 자료형.Kind()
}

func F인터페이스_모음_입력값_검사(값_모음 []any) error {
	switch len(값_모음) {
	case 0:
		return nil
	case 1:
		if _, ok := 값_모음[0].([]any); ok {
			return New에러("배열이 아닌 단일값 : 인수로 전달하려면 ...기호를 사용하십시오. ", 값_모음)
		}
	}

	return nil
}

func F문자열_복사(문자열 string) string {
	return (문자열 + " ")[:len(문자열)]
}

func F슬라이스_복사[T ~[]E, E any](값 T) T {
	return slices.Clone(값)
}

func F단일_스레드_모드() { runtime.GOMAXPROCS(1) }

func F멀티_스레드_모드() { runtime.GOMAXPROCS(runtime.NumCPU()) }

func F최대_스레드_수량() int { return runtime.GOMAXPROCS(-1) }

func F단일_스레드_모드임() bool {
	if runtime.GOMAXPROCS(-1) == 1 {
		return true
	} else {
		return false
	}
}

func F멀티_스레드_모드임() bool {
	return !F단일_스레드_모드임()
}

func Ch공통_종료() chan T신호 {
	return ch공통_종료_채널
}

func F공통_종료_채널_닫힘() bool {
	select {
	case <-ch공통_종료_채널:
		return true
	default:
		return false
	}
}

// once공통_종료_채널_닫기 : ch공통_종료_채널은 재설정되지 않으므로, sync.Once로 이중 close를 원천 차단한다.
var once공통_종료_채널_닫기 sync.Once

func F공통_종료_채널_닫기() {
	once공통_종료_채널_닫기.Do(func() { close(ch공통_종료_채널) })
}

func F파일_존재함(파일경로 string) bool {
	_, 에러 := os.Stat(파일경로)
	return 에러 == nil
}

func F파일_없음(파일경로 string) bool {
	_, 에러 := os.Stat(파일경로)
	return os.IsNotExist(에러)
}

func F파일_삭제(파일경로 string) error {
	return os.Remove(파일경로)
}

func F파일_복사(소스_경로, 복사본_경로 string) (에러 error) {
	defer S예외처리{M에러: &에러}.S실행()

	소스_파일 := F확인2(os.Open(소스_경로))
	defer 소스_파일.Close()

	복사본_파일 := F확인2(os.Create(복사본_경로))
	defer 복사본_파일.Close()

	F확인2(io.Copy(복사본_파일, 소스_파일))
	F확인1(복사본_파일.Sync())

	return nil
}

func F실행파일_검색(파일명 string) (경로 string, 에러 error) {
	if runtime.GOOS == "windows" {
		파일명_소문자 := strings.ToLower(파일명)
		if !strings.HasSuffix(파일명_소문자, ".exe") &&
			!strings.HasSuffix(파일명_소문자, ".dll") {
			return "", New에러with출력("exe 파일이나 dll파일만 가능합니다. %v", 파일명)
		}
	}

	return exec.LookPath(파일명)
}

func F파일_검색(검색_시작_디렉토리, 파일명 string, 기간 time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 기간)
	defer cancel()

	파일명_소문자 := strings.ToLower(파일명)
	ch응답 := make(chan any, 1)
	응답_보냄 := false
	파일_없음_신호 := errors.New("지정된 파일이 해당 위치에서 발견되지 않았습니다")

	go func() {
		_ = filepath.WalkDir(검색_시작_디렉토리, func(파일경로 string, 진입점 fs.DirEntry, 에러 error) error {
			// 타임아웃을 감지하면 탐색을 즉시 중단하여 goroutine 리크를 방지.
			if ctx.Err() != nil {
				return ctx.Err()
			}

			switch {
			case 에러 != nil:
				if os.IsPermission(에러) { // OS 및 언어에 무관한 파일 권한 에러 판별
					return nil
				}

				F문자열_출력("예상하지 못한 에러 발생 : %v\n%v", 파일경로, 에러)
				ch응답 <- 에러
				응답_보냄 = true
				return 에러
			case 진입점.IsDir():
				return nil
			case 파일명_소문자 == strings.ToLower(진입점.Name()):
				ch응답 <- 파일경로
				응답_보냄 = true
				return fs.SkipAll // 탐색 전체 중단
			default:
				return nil
			}
		})

		// WalkDir이 파일을 찾지 못하고 탐색을 끝냈을 때 '파일_없음_신호'를 보낸다.
		if !응답_보냄 {
			ch응답 <- 파일_없음_신호
		}
	}()

	select {
	case 응답 := <-ch응답:
		switch 변환값 := 응답.(type) {
		case error:
			return "", New에러with출력("'%v' : 파일을 찾을 수 없습니다.\n%v", 파일명, 변환값)
		case string:
			return 변환값, nil
		default:
			panic(New에러("F파일_검색() 예상하지 못한 자료형 '%T' '%v'", 응답, 응답))
		}
	case <-ctx.Done():
		return "", New에러with출력("'%v' : 파일 검색 타임아웃", 파일명)
	}
}

func F실행경로_추가(파일경로 string) error {
	실행경로_수정_잠금.Lock()
	defer 실행경로_수정_잠금.Unlock()

	디렉토리명, 에러 := F디렉토리명(파일경로)
	if 에러 != nil {
		return 에러
	}

	// filepath.Clean : OS 규칙에 맞게 '슬래시/역슬래시 통일'과 '후행 구분자 제거'를 수행한다.
	디렉토리명 = filepath.Clean(디렉토리명)
	기존_실행경로 := os.Getenv("PATH")

	// Windows 경로 대소문자 무시, 그 외 OS는 대소문자 구분.
	경로_동일_여부 := strings.EqualFold
	if runtime.GOOS != "windows" {
		경로_동일_여부 = func(좌변, 우변 string) bool { return 좌변 == 우변 }
	}

	// OS별 경로 목록 구분자(filepath.SplitList)로 분리해 항목 단위로 비교.
	for _, 항목 := range filepath.SplitList(기존_실행경로) {
		if 항목 = F앞뒤_공백_제거(항목); 항목 == "" {
			continue
		} else if 경로_동일_여부(filepath.Clean(항목), 디렉토리명) {
			return nil // 이미 경로에 포함되어 있음.
		}
	}

	return os.Setenv("PATH", 디렉토리명+string(os.PathListSeparator)+기존_실행경로)
}

func F디렉토리명(파일경로 string) (string, error) {
	파일정보, 에러 := os.Stat(파일경로)

	switch {
	case 에러 != nil && os.IsNotExist(에러):
		return "", New에러("파일이 존재하지 않습니다.\n%v", 파일경로)
	case 에러 != nil:
		return "", 에러
	case 파일정보.IsDir():
		return 파일경로, nil
	default:
		return filepath.Dir(파일경로), nil
	}
}

func F현재_디렉토리() string {
	return F확인2(os.Getwd())
}

// F문자열_삽입은 대상_문자열의 위치 인덱스에 삽입할_문자열을 끼워 넣는다.
// 위치는 글자(rune) 기준 인덱스이며, 0~글자수 범위의 값만 허용한다.
func F문자열_삽입(대상_문자열 string, 삽입할_문자열 string, 위치 int) string {
	글자_모음 := []rune(대상_문자열)
	if len(글자_모음) < 위치 {
		panic(New에러("대상 문자열의 길이가 너무 짧습니다. %v %v '%v'", len(글자_모음), 위치, 대상_문자열))
	}

	버퍼 := new(strings.Builder)
	버퍼.WriteString(string(글자_모음[:위치]))
	버퍼.WriteString(삽입할_문자열)
	버퍼.WriteString(string(글자_모음[위치:]))

	return 버퍼.String()
}

func F파일에_값_저장(값 any, 파일명 string, 파일_잠금 sync.Locker) (에러 error) {
	defer S예외처리{M에러: &에러}.S실행()

	if 파일_잠금 != nil {
		파일_잠금.Lock()
		defer 파일_잠금.Unlock()
	}

	파일 := F확인2(os.Create(파일명))
	defer 파일.Close()

	F확인1(gob.NewEncoder(파일).Encode(값))

	for range 10 {
		if 에러 = 파일.Sync(); 에러 == nil {
			break
		}
	}

	return 에러
}

func F파일에서_값_읽기(값_포인터 any, 파일명 string, 파일_잠금 sync.Locker) (에러 error) {
	defer S예외처리{M에러: &에러, M에러_실행: func() {
		// 제로값으로 설정.
		reflect.ValueOf(값_포인터).Elem().Set(reflect.Zero(reflect.TypeOf(값_포인터).Elem()))
	}}.S실행()

	switch 잠금 := 파일_잠금.(type) {
	case nil: // 아무 것도 하지 않음.
		break
	case *sync.RWMutex: // RWMutex이면 읽기 잠금.
		잠금.RLock()
		defer 잠금.RUnlock()
	default:
		파일_잠금.Lock()
		defer 파일_잠금.Unlock()
	}

	// nil 값은 reflect.Invalid로 변환되어서 여기서 걸러짐.
	F조건부_패닉(F종류(값_포인터) != reflect.Pointer, "포인터형이 아님. %T", 값_포인터)

	파일 := F확인2(os.Open(파일명))
	defer 파일.Close()

	if 에러 = gob.NewDecoder(파일).Decode(값_포인터); 에러 != nil && errors.Is(에러, io.EOF) { // 빈 파일(기록 없음)
		reflect.ValueOf(값_포인터).Elem().Set(reflect.Zero(reflect.TypeOf(값_포인터).Elem()))
		return nil
	}

	return
}

func JSON_파일_저장(값 any, 파일명 string) (에러 error) {
	if 바이트_모음, 에러 := F인코딩(JSON, 값); 에러 != nil {
		return 에러
	} else {
		return os.WriteFile(파일명, 바이트_모음, 0644)
	}
}

func JSON_파일_읽기(파일명 string, 반환값 any) (에러 error) {
	if !F파일_존재함(파일명) {
		return New에러("해당 파일이 존재하지 않음. '%s'", 파일명)
	} else if 바이트_모음, 에러 := os.ReadFile(파일명); 에러 != nil {
		return 에러
	} else {
		return F디코딩(JSON, 바이트_모음, 반환값)
	}
}

func CSV쓰기(레코드_모음 [][]string, 파일명 string, 파일_잠금 sync.Locker) (에러 error) {
	defer S예외처리{M에러: &에러}.S실행()

	if 파일_잠금 != nil {
		파일_잠금.Lock()
		defer 파일_잠금.Unlock()
	}

	파일 := F확인2(os.Create(파일명))
	defer 파일.Close()

	csv기록기 := csv.NewWriter(파일)

	for _, 레코드 := range 레코드_모음 {
		F확인1(csv기록기.Write(레코드))
	}

	csv기록기.Flush()
	F확인1(csv기록기.Error())

	return nil
}

func CSV읽기(파일명 string, 구분자 rune, 파일_잠금 sync.Locker) (레코드_모음 [][]string, 에러 error) {
	defer S예외처리{M에러: &에러, M에러_실행: func() { 레코드_모음 = nil }}.S실행()

	switch 잠금 := 파일_잠금.(type) {
	case nil: // 아무 것도 하지 않음.
		break
	case *sync.RWMutex: // RWMutex이면 읽기 잠금.
		잠금.RLock()
		defer 잠금.RUnlock()
	default:
		파일_잠금.Lock()
		defer 파일_잠금.Unlock()
	}

	파일 := F확인2(os.Open(파일명))
	defer 파일.Close()

	csv리더 := csv.NewReader(파일)
	csv리더.Comma = 구분자

	return csv리더.ReadAll()
}

func F환경변수(키 string) string {
	return os.Getenv(키)
}

func F홈_디렉토리() string {
	return F확인2(os.UserHomeDir())
}

func GOPATH() string {
	GOPATH := F환경변수("GOPATH")

	if GOPATH == "" {
		GOPATH = F홈_디렉토리() + `/go` // Go 1.8부터 생긴 디폴트 GOPATH
	}

	return GOPATH
}

func GOROOT() (GOROOT string) {
	GOROOT = F앞뒤_공백_제거(F환경변수("GOROOT"))

	if GOROOT != "" {
		return GOROOT
	}

	switch runtime.GOOS {
	case "windows":
		if F파일_존재함(`C:\Go\bin\go.exe`) {
			GOROOT = `C:\Go`
		} else if F파일_존재함(`C:\Program Files\Go\bin\go.exe`) {
			GOROOT = `C:\Program Files\Go`
		} else if F파일_존재함(`D:\Program Files\Go\bin\go.exe`) {
			GOROOT = `D:\Program Files\Go`
		} else if F파일_존재함(`E:\Program Files\Go\bin\go.exe`) {
			GOROOT = `E:\Program Files\Go`
		} else if F파일_존재함(path.Join(F홈_디렉토리(), "go", "bin", "go.exe")) {
			GOROOT = path.Join(F홈_디렉토리(), "go")
		} else if 경로, 에러 := F실행파일_검색("go.exe"); 에러 == nil && 경로 != "" {
			경로 = F앞뒤_공백_제거(경로)
			GOROOT = strings.Replace(경로, `\bin\go.exe`, "", -1)
		}
	default:
		if F파일_존재함(`/usr/local/go/bin/go`) {
			GOROOT = `/usr/local/go`
		} else if F파일_존재함(path.Join(F홈_디렉토리(), "go", "bin", "go")) {
			GOROOT = path.Join(F홈_디렉토리(), "go")
		} else if 경로, 에러 := F실행파일_검색("go"); 에러 == nil && 경로 != "" {
			경로 = F앞뒤_공백_제거(경로)
			GOROOT = strings.Replace(경로, `/bin/go`, "", -1)
		}
	}

	return GOROOT
}

func F지금() time.Time {
	return time.Now()
}

func F금일() time.Time {
	return F2일자(time.Now())
}

func F금월() time.Month {
	return time.Now().Month()
}

func F금월_1일() time.Time {
	지금 := time.Now()

	return time.Date(지금.Year(), 지금.Month(), 1, 0, 0, 0, 0, 지금.Location())
}

func F전월(인수_모음 ...time.Month) time.Month {
	var 기준월 time.Month

	if len(인수_모음) > 0 {
		기준월 = 인수_모음[0]
	} else {
		기준월 = F금월()
	}

	if 기준월 == time.January {
		return time.December
	} else {
		return 기준월 - 1
	}
}

func F전월_1일() time.Time {
	전월 := F전월_마지막일()

	return time.Date(전월.Year(), 전월.Month(), 1, 0, 0, 0, 0, 전월.Location())
}

func F전월_마지막일() time.Time {
	return F금월_1일().Add(-1 * P1일)
}

func F명월(인수_모음 ...time.Month) time.Month {
	var 기준월 time.Month

	if len(인수_모음) == 0 {
		기준월 = F금월()
	} else {
		기준월 = 인수_모음[0]
	}

	if 기준월 == time.December {
		return time.January
	} else {
		return 기준월 + 1
	}
}

func F명월_1일() time.Time {
	지금 := time.Now()

	if 금월 := F금월(); 금월 == time.December {
		return time.Date(지금.Year()+1, time.January, 1, 0, 0, 0, 0, 지금.Location())
	} else {
		return time.Date(지금.Year(), 금월+1, 1, 0, 0, 0, 0, 지금.Location())
	}
}

func F맵_키_모음[K comparable, V any](맵 map[K]V) []K {
	return slices.Collect(maps.Keys(맵))
}

func F맵_값_모음[K comparable, V any](맵 map[K]V) []V {
	return slices.Collect(maps.Values(맵))
}

func F2맵[T comparable](값_모음 []T) (맵 map[T]S비어있음) {
	맵 = make(map[T]S비어있음)

	for _, 값 := range 값_모음 {
		맵[값] = S비어있음{}
	}

	return 맵
}

func F패닉2에러(함수 any, 추가_매개변수 ...any) (에러 error) {
	defer S예외처리{M에러: &에러, M출력_숨김: new(true)}.S실행()

	인수_모음 := make([]reflect.Value, len(추가_매개변수))

	for i := range 인수_모음 {
		인수_모음[i] = reflect.ValueOf(추가_매개변수[i])
	}

	reflect.ValueOf(함수).Call(인수_모음)

	return nil
}

func F패닉억제_호출(함수 any, 추가_매개변수 ...any) {
	F패닉2에러(함수, 추가_매개변수...)
}

func F오차(값1 any, 값2 any) float64 {
	return math.Abs(F확인2(F2실수(값1)) - F확인2(F2실수(값2)))
}

func F오차율_퍼센트(값1 any, 값2 any) float64 {
	실수1, 실수2 := F확인2(F2실수(값1)), F확인2(F2실수(값2))
	오차율1, 오차율2 := float64(0), float64(0)

	if 실수1 != 0 {
		오차율1 = math.Abs((실수1-실수2)/실수1) * 100
	}

	if 실수2 != 0 {
		오차율2 = math.Abs((실수2-실수1)/실수2) * 100
	}

	return math.Max(오차율1, 오차율2)
}

func F포맷된_문자열(포맷_문자열 string, 추가_매개변수 ...any) string {
	if len(추가_매개변수) == 0 {
		return 포맷_문자열
	}

	return fmt.Sprintf(포맷_문자열, 추가_매개변수...)
}

// F주말_여부 : 지정 일자가 토요일·일요일인지 여부.
func F주말_여부(일자 time.Time) bool {
	요일 := 일자.Weekday()

	return 요일 == time.Saturday || 요일 == time.Sunday
}

// F공휴일_여부 : 법정 공휴일인지 판정. 대체 공휴일 여부는 규정이 너무 복잡하여 구현하지 않음.
// 5/1(노동자의 날)·7/17(제헌절)은 2026년에 지정된 공휴일이므로 연도 조건을 확인한다.
func F공휴일_여부(기준일 time.Time) bool {
	월일 := F일자2정수(기준일) % 10000
	switch 월일 {
	case 101, // 새해 신정 - '관공서의 공휴일에 관한 규정'(대통령령)에 지정.
		301,  // 삼일절 - '국경일에 관한 법률'에 지정.
		505,  // 어린이 날 - '관공서의 공휴일에 관한 규정'(대통령령)에 지정.
		606,  // 현충일 - '관공서의 공휴일에 관한 규정'(대통령령)에 지정.
		815,  // 광복절 - '국경일에 관한 법률'에 지정.
		1003, // 개천절 - '국경일에 관한 법률'에 지정.
		1009, // 한글날 - '국경일에 관한 법률'에 지정.
		1225: // 크리스마스 - '관공서의 공휴일에 관한 규정'(대통령령)에 지정.
		return true
	case 501: // 노동자의 날 - '관공서의 공휴일에 관한 규정'(대통령령)에 2026년부터 공휴일로 지정.
		return 기준일.Year() >= 2026
	case 717: // 제헌절 - '국경일에 관한 법률'에 2026년부터 18년만에 공휴일로 지정.
		return 기준일.Year() >= 2026
	}

	// '관공서의 공휴일에 관한 규정'(대통령령)에 지정. 음력 기준.
	// 설날(구정) 연휴 : 설날 전날, 설날, 설날 다음 날(음력 12월 말일, 1월 1일, 2일)
	// 추석 연휴 : 추석 전날, 추석, 추석 다음 날(음력 8월 14일, 15일, 16일)
	// 부처님 오신 날 : 음력 4월 8일
	carbon기준일 := carbon.CreateFromStdTime(기준일.In(P한국))
	기준일_음력 := carbon기준일.Lunar()
	명일_음력 := carbon기준일.AddDay().Lunar()

	기준일_음력_월, 기준일_음력_일 := 기준일_음력.Month(), 기준일_음력.Day()
	명일_음력_월, 명일_음력_일 := 명일_음력.Month(), 명일_음력.Day()

	if (기준일_음력_월 == 1 && (기준일_음력_일 == 1 || 기준일_음력_일 == 2)) ||
		(명일_음력_월 == 1 && 명일_음력_일 == 1) {
		return true // 설날 연휴
	} else if 기준일_음력_월 == 8 &&
		(기준일_음력_일 == 14 ||
			기준일_음력_일 == 15 ||
			기준일_음력_일 == 16) {
		return true // 추석 연휴
	} else if 기준일_음력_월 == 4 && 기준일_음력_일 == 8 {
		return true // 부처님 오신 날
	}

	return false
}
