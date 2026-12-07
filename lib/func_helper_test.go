package lib

import (
	"context"
	"errors"
	"math"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/ghts/ghts/lib/test_helper"
)

func TestF문자열_검색_복수_정규식(t *testing.T) {
	t.Parallel()

	검색_대상 := "aabbcc <span>xxx2006.01.02xxx</span> ddeeff"
	정규식_문자열_모음 := []string{
		`<span>.*[0-9]{4}.[0-9]{1,2}.[0-9]{1,2}.*</span>`,
		`[0-9]{4}.[0-9]{1,2}.[0-9]{1,2}`}

	검색_결과 := F정규식_검색(검색_대상, 정규식_문자열_모음)

	th.F테스트_같음(t, 검색_결과, "2006.01.02")
}

func TestF최대값(t *testing.T) {
	t.Parallel()
	th.F테스트_같음(t, F최대값(-1, 1), 1)
	th.F테스트_같음(t, F최대값(1, -1), 1)

	// NaN은 위치와 무관하게 제외
	th.F테스트_같음(t, F최대값(math.NaN(), 1, 2), 2)
	th.F테스트_같음(t, F최대값(1, math.NaN(), 2), 2)
	th.F테스트_같음(t, F최대값[float32](float32(math.NaN()), 1, 2), 2) // float32 → float64 변환 후 math.IsNaN
	th.F테스트_패닉_발생(t, func() { F최대값(math.NaN(), math.NaN()) })
}

func TestF최소값(t *testing.T) {
	t.Parallel()
	th.F테스트_같음(t, F최소값(-1, 1), -1)
	th.F테스트_같음(t, F최소값(1, -1), -1)

	// NaN은 위치와 무관하게 제외
	th.F테스트_같음(t, F최소값(math.NaN(), 1, 2), 1)
	th.F테스트_같음(t, F최소값(1, math.NaN(), 2), 1)
	th.F테스트_패닉_발생(t, func() { F최소값(math.NaN(), math.NaN()) })
}

func TestF차최대값(t *testing.T) {
	t.Parallel()
	th.F테스트_같음(t, F차최대값(1, 3), 1)
	th.F테스트_같음(t, F차최대값(5, 5, 3), 3) // 최대값보다 작은 값 중 가장 큰 값
	th.F테스트_같음(t, F차최대값(5, 5), 5)    // 전 원소 동일 → 최대값과 같음

	th.F테스트_같음(t, F차최대값(math.NaN(), 1, 2), 1)         // NaN 제외 후 [1, 2]
	th.F테스트_패닉_발생(t, func() { F차최대값(math.NaN(), 1) }) // 유효값 2개 미만
}

func TestF차최소값(t *testing.T) {
	t.Parallel()
	th.F테스트_같음(t, F차최소값(1, 3), 3)
	th.F테스트_같음(t, F차최소값(1, 1, 3, 5), 3) // 최소값보다 큰 값 중 가장 작은 값 (정렬 [1,1,3,5])
	th.F테스트_같음(t, F차최소값(7, 7), 7)       // 전 원소 동일 → 최소값과 같음

	th.F테스트_같음(t, F차최소값(math.NaN(), 1, 2), 2)         // NaN 제외 후 [1, 2]
	th.F테스트_패닉_발생(t, func() { F차최소값(math.NaN(), 1) }) // 유효값 2개 미만
}

func TestF최대N최소(t *testing.T) {
	t.Parallel()

	최대값, 최소값 := F최대N최소(3, 1, 2)
	th.F테스트_같음(t, 최대값, 3)
	th.F테스트_같음(t, 최소값, 1)

	최대값_실수, 최소값_실수 := F최대N최소[float64](math.NaN(), 3, 1) // NaN 제외
	th.F테스트_같음(t, 최대값_실수, 3.0)
	th.F테스트_같음(t, 최소값_실수, 1.0)

	th.F테스트_패닉_발생(t, func() { F최대N최소(math.NaN()) }) // 유효값 없음
}

func TestF차최대N차최소(t *testing.T) {
	t.Parallel()

	차최대값, 차최소값 := F차최대N차최소(2, 1)
	th.F테스트_같음(t, 차최대값, 1)
	th.F테스트_같음(t, 차최소값, 2)

	차최대값, 차최소값 = F차최대N차최소(5, 5, 3, 1, 4) // 정렬 [1,3,4,5,5]
	th.F테스트_같음(t, 차최대값, 4)               // 최대값(5)보다 작은 값 중 가장 큰 값
	th.F테스트_같음(t, 차최소값, 3)               // 최소값(1)보다 큰 값 중 가장 작은 값

	차최대값, 차최소값 = F차최대N차최소(7, 7, 7) // 전 원소 동일
	th.F테스트_같음(t, 차최대값, 7)
	th.F테스트_같음(t, 차최소값, 7)

	차최대값_실수, 차최소값_실수 := F차최대N차최소[float64](math.NaN(), 5, 5, 3) // NaN 제외 후 [3,5,5]
	th.F테스트_같음(t, 차최대값_실수, 3.0)
	th.F테스트_같음(t, 차최소값_실수, 5.0)

	th.F테스트_패닉_발생(t, func() { F차최대N차최소(1) })             // 입력 2개 미만
	th.F테스트_패닉_발생(t, func() { F차최대N차최소(math.NaN(), 1) }) // 유효값 2개 미만
}

func TestF중간값(t *testing.T) {
	t.Parallel()
	th.F테스트_같음(t, F중간값(-1, 0, 1), 0)
	th.F테스트_같음(t, F중간값(100, 100, 0), 100)
	th.F테스트_같음(t, F중간값(100, 0, 0), 0)
}

func TestF절대값(t *testing.T) {
	t.Parallel()

	th.F테스트_같음(t, F절대값(-1), 1.0)
	th.F테스트_같음(t, F절대값(1), 1.0)
	th.F테스트_같음(t, F절대값(int64(-1)), 1.0)
	th.F테스트_같음(t, F절대값(int64(1)), 1.0)
	th.F테스트_같음(t, F절대값(float32(-1.0)), 1.0)
	th.F테스트_같음(t, F절대값(float32(1.0)), 1.0)
	th.F테스트_같음(t, F절대값(-1.0), 1.0)
	th.F테스트_같음(t, F절대값(1.0), 1.0)

	// 2^53 초과 큰 정수: float64 경유 시 반올림으로 1 줄어드는 정밀도 손실 회귀 방지
	th.F테스트_같음(t, F절대값(int64(1<<53+1)), int64(1<<53+1))
	th.F테스트_같음(t, F절대값(-int64(1<<53+1)), int64(1<<53+1))
	th.F테스트_같음(t, F절대값(-math.MaxInt64), math.MaxInt64)

	// 정수 최솟값: 절대값으로 표현 불가(음수 래핑)이므로 패닉해야 함
	th.F테스트_패닉_발생(t, func() { _ = F절대값(math.MinInt64) })
}

func TestF문자열_복사(t *testing.T) {
	t.Parallel()

	th.F테스트_같음(t, F문자열_복사("12 34 "), "12 34 ")
}

// 이하 최대 스레드 수량 관련 함수

func TestF단일_스레드_모드(t *testing.T) {
	최대_스레드_수량_원본 := runtime.GOMAXPROCS(-1)
	defer func() {
		runtime.GOMAXPROCS(최대_스레드_수량_원본)
	}()

	runtime.GOMAXPROCS(2)
	F단일_스레드_모드()

	th.F테스트_같음(t, runtime.GOMAXPROCS(-1), 1)
}

func TestF멀티_스레드_모드(t *testing.T) {
	최대_스레드_수량_원본 := runtime.GOMAXPROCS(-1)
	defer func() {
		runtime.GOMAXPROCS(최대_스레드_수량_원본)
	}()

	runtime.GOMAXPROCS(1)
	F멀티_스레드_모드()

	th.F테스트_같음(t, runtime.GOMAXPROCS(-1), runtime.NumCPU())
}

func TestF단일_스레드_모드임(t *testing.T) {
	최대_스레드_수량_원본 := runtime.GOMAXPROCS(-1)
	defer func() {
		runtime.GOMAXPROCS(최대_스레드_수량_원본)
	}()

	F단일_스레드_모드()
	th.F테스트_참임(t, F단일_스레드_모드임())

	F멀티_스레드_모드()
	th.F테스트_거짓임(t, F단일_스레드_모드임())
}

func TestF멀티_스레드_모드임(t *testing.T) {
	최대_스레드_수량_원본 := runtime.GOMAXPROCS(-1)
	defer func() {
		runtime.GOMAXPROCS(최대_스레드_수량_원본)
	}()

	F단일_스레드_모드()
	th.F테스트_거짓임(t, F멀티_스레드_모드임())

	F멀티_스레드_모드()
	th.F테스트_참임(t, F멀티_스레드_모드임())
}

func TestF실행파일_검색(t *testing.T) {
	var 파일명 string

	switch runtime.GOOS {
	case "windows":
		파일명 = "go.exe"
	default:
		파일명 = "go"
	}

	파일경로, 에러 := F실행파일_검색(파일명)
	th.F테스트_에러없음(t, 에러)
	th.F테스트_다름(t, strings.TrimSpace(파일경로), "")
	th.F테스트_참임(t, strings.HasSuffix(파일경로, 파일명))
}

func TestF파일경로_검색(t *testing.T) {
	var 파일명 string

	switch runtime.GOOS {
	case "windows":
		파일명 = "go.exe"
	default:
		파일명 = "go"
	}

	파일경로, 에러 := F파일_검색(filepath.Join(GOROOT(), "bin"), 파일명, P1분)
	th.F테스트_에러없음(t, 에러)
	th.F테스트_다름(t, strings.TrimSpace(파일경로), "")
	th.F테스트_참임(t, strings.HasSuffix(파일경로, 파일명))
}

func TestCSV파일에_값_저장_및_읽기(t *testing.T) {
	원본 := [][]string{
		{"first_name", "last_name", "username"},
		{"Rob", "Pike", "rob"},
		{"Ken", "Thompson", "ken"},
		{"Robert", "Griesemer", "gri"}}

	const 파일명 = "csv_test.csv"
	CSV쓰기(원본, 파일명, nil)
	복제본, 에러 := CSV읽기(파일명, ',', nil)
	th.F테스트_에러없음(t, 에러)
	th.F테스트_같음(t, len(복제본), len(원본))
	th.F테스트_같음(t, len(복제본[0]), len(원본[0]))

	for i := range 원본 {
		for j := 0; j < len(원본[i]); j++ {
			th.F테스트_같음(t, 원본[i][j], 복제본[i][j])
		}
	}
}

func TestF평균_표준편차(t *testing.T) {
	값_모음 := make([]float64, 100)

	for i := range 100 {
		값_모음[i] = float64(i + 1)
	}

	th.F테스트_같음(t, F평균(값_모음...), 50.5)
	th.F테스트_같음(t, F표준_편차(값_모음...), 29.0114919)
}

func TestF윈저_평균(t *testing.T) {
	t.Run("정렬_핵심_검증_시간순_입력", func(t *testing.T) {
		// 핵심: 입력이 시간순(값순 아님)이어도 최소·최대 값을 제거해야 함.
		// 9개 시간순 가격에서 제거_개수=3 → 정렬 후 작은 값 3개·큰 값 3개 제거, 남는 값의 평균.
		시간순_가격 := []float64{100, 90, 110, 85, 120, 80, 130, 75, 140}

		// (참고) 정렬하지 않은 채 순서대로 양단을 잘라내면 나오는 잘못된 결과
		정렬_없음_잘라낸_평균 := F합계(시간순_가격[3:6]...) / float64(3) // [85,120,80] → 95

		th.F테스트_같음(t, F윈저_평균[float64](시간순_가격, 3), 100) // 정렬 후 [90,100,110]
		if F윈저_평균[float64](시간순_가격, 3) == 정렬_없음_잘라낸_평균 {
			t.Errorf("정렬이 이루어지지 않았습니다. 정렬 없이 양단을 잘라낸 결과(%v)와 같음", 정렬_없음_잘라낸_평균)
		}
	})

	t.Run("기본_윈저_평균_소형", func(t *testing.T) {
		// 정렬 후 [1,2,3,4,5] → 최소·최대 1개 제거 → [2,3,4] = 3
		th.F테스트_같음(t, F윈저_평균([]float64{5, 1, 4, 2, 3}, 1), 3)
	})

	t.Run("오름차순_정렬_입력", func(t *testing.T) {
		// [1,2,3,4,5,6] → 3,4 남음 → 3.5
		th.F테스트_같음(t, F윈저_평균([]float64{1, 2, 3, 4, 5, 6}, 2), 3.5)
	})

	t.Run("정수_자료형", func(t *testing.T) {
		// 정렬 후 [1,3,5,7,9] → 1,9 제거 → [3,5,7] = 5
		th.F테스트_같음(t, F윈저_평균([]int{9, 1, 5, 3, 7}, 1), 5)
	})

	t.Run("NaN_제거_후_처리", func(t *testing.T) {
		// NaN 제거 후 정렬 [2,3,4,5,10] → 2,10 제거 → [3,4,5] = 4
		th.F테스트_같음(t, F윈저_평균([]float64{math.NaN(), 10, 2, 3, 4, 5, math.NaN()}, 1), 4)
	})

	t.Run("제거_개수_제로_단순_평균", func(t *testing.T) {
		th.F테스트_같음(t, F윈저_평균([]float64{4, 1, 3, 2}, 0), 2.5)
	})

	t.Run("제거_개수_경계_정확히_남는_값_1개", func(t *testing.T) {
		// len=5, 2*제거_개수=4 → 5>4로 유효, 남는 값 [3]
		th.F테스트_같음(t, F윈저_평균([]float64{1, 2, 3, 4, 5}, 2), 3)
	})

	t.Run("패닉_제거_개수_음수", func(t *testing.T) {
		th.F테스트_패닉_발생(t, func() { F윈저_평균[float64]([]float64{1, 2, 3, 4}, -1) })
	})

	t.Run("패닉_값_너무_적어_남는_값_없음", func(t *testing.T) {
		// len=4, 2*제거_개수=4 → 4<=4로 유효하지 않음
		th.F테스트_패닉_발생(t, func() { F윈저_평균[float64]([]float64{1, 2, 3, 4}, 2) })
	})
}

func TestF홈_디렉토리(t *testing.T) {
	th.F테스트_패닉_없음(t, F홈_디렉토리)

	홈_디렉토리 := F홈_디렉토리()

	switch runtime.GOOS {
	case "windows":
		th.F테스트_참임(t, strings.Contains(홈_디렉토리, `:\Users\`))
	case "darwin":
		th.F테스트_참임(t, strings.HasPrefix(홈_디렉토리, `/Users/`))
	case "linux":
		th.F테스트_참임(t, strings.HasPrefix(홈_디렉토리, `/home/`))
	default:
		t.Errorf("예상하지 못한 경우.")
	}
}

func TestF포트_닫힘_확인(t *testing.T) {
	t.Parallel()

	// 리스너가 열린 포트 → "열림"(닫힘 판정 거짓). T주소의 값은 실제 포트-최소값이므로 역산한다.
	리스너, 에러 := net.Listen("tcp", "127.0.0.1:0")
	th.F테스트_에러없음(t, 에러)
	defer 리스너.Close()

	열린_포트 := 리스너.Addr().(*net.TCPAddr).Port
	주소 := T주소(열린_포트 - 포트_번호_최소값)

	th.F테스트_거짓임(t, F포트_닫힘_확인(주소))

	// 리스너를 닫으면 dial이 연결 거부를 받아 "닫힘"(정상 상태라 로그 출력 없음).
	리스너.Close()
	th.F테스트_참임(t, F포트_닫힘_확인(주소))
}

func Test정상적_접속_실패(t *testing.T) {
	t.Parallel()

	// 타임아웃 — OS별 래핑 차이(context.DeadlineExceeded=Windows, os.ErrDeadlineExceeded=Unix 계열)를 모두 수용. (Go 1.26 실측 확인)
	th.F테스트_참임(t, f정상적_접속_실패(context.DeadlineExceeded))
	th.F테스트_참임(t, f정상적_접속_실패(os.ErrDeadlineExceeded))

	// 연결 거부 — Unix 계열 ECONNREFUSED (모든 OS에서 비교 대상)
	th.F테스트_참임(t, f정상적_접속_실패(&os.SyscallError{Err: syscall.ECONNREFUSED}))

	if runtime.GOOS == "windows" {
		// Windows는 dial 에러 체인에 WSAECONNREFUSED(10061)가 들어온다. (Go 1.26 실측 확인)
		th.F테스트_참임(t, f정상적_접속_실패(&os.SyscallError{Err: syscall.Errno(10061)}))
	}

	// 예상 밖 에러 — 호출부 로그 대상이므로 false.
	th.F테스트_거짓임(t, f정상적_접속_실패(&net.DNSError{Name: "x.invalid", Err: "no such host"}))
	th.F테스트_거짓임(t, f정상적_접속_실패(errors.New("예상하지 못한 에러")))
}

// TestF공휴일_여부 : 공휴일 여부 판정.
func TestF공휴일_여부(t *testing.T) {
	일자25 := func(월 time.Month, 일 int) time.Time {
		return time.Date(2025, 월, 일, 0, 0, 0, 0, time.Local)
	}

	일자26 := func(월 time.Month, 일 int) time.Time {
		return time.Date(2026, 월, 일, 0, 0, 0, 0, time.Local)
	}

	일자27 := func(월 time.Month, 일 int) time.Time {
		return time.Date(2027, 월, 일, 0, 0, 0, 0, time.Local)
	}

	// 연도 조건 없는 법정 공휴일
	for _, 기준일 := range []time.Time{
		일자27(time.January, 1),   // 신정
		일자27(time.March, 1),     // 삼일절
		일자27(time.May, 5),       // 어린이 날
		일자27(time.June, 6),      // 현충일
		일자27(time.August, 15),   // 광복절
		일자27(time.October, 3),   // 개천절
		일자27(time.October, 9),   // 한글날
		일자27(time.December, 25), // 기독탄신일
	} {
		th.F테스트_참임(t, F공휴일_여부(기준일))
	}

	for _, 기준일 := range []time.Time{
		일자27(time.April, 1),
		일자27(time.July, 25),
		일자27(time.September, 30),
		일자27(time.November, 25),
	} {
		th.F테스트_거짓임(t, F공휴일_여부(기준일))
	}

	// 연도 조건 공휴일 : 5/1(노동자의 날)·7/17(제헌절)은 2026년에 지정됨. 이전 연도는 휴일이 아님.
	for _, 기준일 := range []time.Time{
		일자25(time.May, 1),   // 노동자의 날 지정 이전
		일자25(time.July, 17), // 제헌절 재지정 이전
	} {
		th.F테스트_거짓임(t, F공휴일_여부(기준일))
	}

	for _, 기준일 := range []time.Time{
		일자26(time.May, 1),   // 노동자의 날 (2026년부터)
		일자26(time.July, 17), // 제헌절 (2026년 재지정)
	} {
		th.F테스트_참임(t, F공휴일_여부(기준일))
	}

	// 음력 명절 — 설날, 추석, 부처님 오신 날

	// 설날 연휴 (음력 12월 말일 / 1월 1일 / 1월 2일).
	for _, 기준일 := range []time.Time{
		일자26(time.February, 16), // 설날 전날 (음력 12월 말일)
		일자26(time.February, 17), // 설날 (음력 1/1)
		일자26(time.February, 18), // 음력 1/2
	} {
		th.F테스트_참임(t, F공휴일_여부(기준일))
	}

	// 추석 연휴 (음력 8월 14~16일).
	for _, 기준일 := range []time.Time{
		일자26(time.September, 24), // 추석 전날 (음력 8/14)
		일자26(time.September, 25), // 추석 (음력 8/15)
		일자26(time.September, 26), // 추석 다음 날 (음력 8/16)
	} {
		th.F테스트_참임(t, F공휴일_여부(기준일))
	}

	// 부처님 오신 날 (음력 4/8).
	th.F테스트_참임(t, F공휴일_여부(일자26(time.May, 24)))

	// 음력 명절 윈도우 바로 바깥.
	for _, 기준일 := range []time.Time{
		일자26(time.February, 15),  // 설날 연휴 전일
		일자26(time.February, 19),  // 음력 1/3 (설날 연휴 이후)
		일자26(time.September, 23), // 음력 8/13 (추석 윈도우 이전)
		일자26(time.September, 27), // 음력 8/17 (추석 윈도우 이후)
		일자26(time.May, 23),       // 부처님 오신 날 전일
		일자26(time.May, 25),       // 부처님 오신 날 다음 날
	} {
		th.F테스트_거짓임(t, F공휴일_여부(기준일))
	}
}

func TestF모집단_표준_편차(t *testing.T) {
	t.Parallel()

	// 빈 입력 → 패닉
	th.F테스트_패닉_발생(t, func() { F모집단_표준_편차[int]() })

	// 단일 값 / 일정 시계열 → 0
	th.F테스트_같음(t, F모집단_표준_편차(7), 0)
	th.F테스트_같음(t, F모집단_표준_편차(3, 3, 3, 3), 0)

	// 교과서식(모집단, 분모 N) : [1,2,3,4,5] 평균 3, 분산 (4+1+0+1+4)/5 = 2 → σ = √2
	th.F테스트_같음(t, F모집단_표준_편차(1, 2, 3, 4, 5), math.Sqrt(2))

	// 표본 표준편차(F표준_편차, 분모 N-1)와 차이 : √(10/4) = √2.5
	th.F테스트_같음(t, F표준_편차(1, 2, 3, 4, 5), math.Sqrt(2.5))
}

func TestF평균N모집단표준편차(t *testing.T) {
	t.Parallel()

	오차_허용범위 := float64(1e-9)

	// [1,5,2,6] : 평균 3.5, 분산 (2.5²+1.5²+1.5²+2.5²)/4 = 4.25
	평균, 표준_편차 := F평균N모집단표준편차(1, 5, 2, 6)
	th.F테스트_참임(t, F오차(평균, 3.5) <= 오차_허용범위, 평균)
	th.F테스트_참임(t, F오차(표준_편차, math.Sqrt(4.25)) <= 오차_허용범위, 표준_편차)

	// 빈 입력 → 패닉
	th.F테스트_패닉_발생(t, func() { F평균N모집단표준편차[int]() })
}

func TestF문자열_삽입(t *testing.T) {
	t.Parallel()

	// ASCII 문자열 : 중간/끝/처음 삽입
	th.F테스트_같음(t, F문자열_삽입("abcdef", "X", 3), "abcXdef")
	th.F테스트_같음(t, F문자열_삽입("abcdef", "X", 0), "Xabcdef")
	th.F테스트_같음(t, F문자열_삽입("abcdef", "X", 6), "abcdefX")

	// 한글 문자열 : 위치가 글자(rune) 기준이어야 함 (바이트 기준이 아님)
	th.F테스트_같음(t, F문자열_삽입("가나다", "X", 1), "가X나다")
	th.F테스트_같음(t, F문자열_삽입("가나다", "X", 3), "가나다X")
	th.F테스트_같음(t, F문자열_삽입("안녕하세요", "-", 3), "안녕하-세요")

	// 한글 + ASCII 혼용
	th.F테스트_같음(t, F문자열_삽입("가나다abc", ".", 3), "가나다.abc")

	// 위치가 글자 수를 초과하면 패닉
	th.F테스트_패닉_발생(t, func() { F문자열_삽입("가나다", "X", 4) })
}

func TestF실행경로_추가(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("PATH 구분자(;) 검증은 Windows 전용이다.")
	}

	임시디렉토리 := t.TempDir()
	임시파일경로 := filepath.Join(임시디렉토리, "가상_DLL.dll")
	if 에러 := os.WriteFile(임시파일경로, []byte("x"), 0o644); 에러 != nil {
		t.Fatal(에러)
	}

	t.Run("PATH에_없으면_추가한다", func(t *testing.T) {
		t.Setenv("PATH", `C:\Windows;C:\Go`)

		if 에러 := F실행경로_추가(임시파일경로); 에러 != nil {
			t.Fatal(에러)
		}

		if !strings.HasPrefix(os.Getenv("PATH"), 임시디렉토리+";") {
			t.Errorf("PATH 최상위에 추가되지 않음 : %s", os.Getenv("PATH"))
		}
	})

	t.Run("마지막_항목_세미콜론_없어도_중복_추가하지_않는다", func(t *testing.T) {
		// 기존 코드(Contains(디렉토리명+";"))는 마지막 항목을 못 찾아 중복 추가했다.
		t.Setenv("PATH", `C:\Windows;`+임시디렉토리)

		if 에러 := F실행경로_추가(임시파일경로); 에러 != nil {
			t.Fatal(에러)
		}

		if 개수 := strings.Count(os.Getenv("PATH"), 임시디렉토리); 개수 != 1 {
			t.Errorf("중복 추가됨(횟수=%d) : %s", 개수, os.Getenv("PATH"))
		}
	})

	t.Run("접두사가_비슷한_다른_경로는_포함으로_판정하지_않는다", func(t *testing.T) {
		// 'C:\Go'와 접두가 같은 'C:\Golang'이 있어도 별개 항목으로 취급해야 한다.
		t.Setenv("PATH", `C:\Windows;`+임시디렉토리+`_접미;C:\Go`)

		if 에러 := F실행경로_추가(임시파일경로); 에러 != nil {
			t.Fatal(에러)
		}

		if !strings.HasPrefix(os.Getenv("PATH"), 임시디렉토리+";") {
			t.Errorf("별개 경로로 취급되어 추가되지 않음 : %s", os.Getenv("PATH"))
		}
	})

	t.Run("슬래시_표기_차이도_동일_경로로_판정한다", func(t *testing.T) {
		t.Setenv("PATH", `C:\Windows;`+strings.ReplaceAll(임시디렉토리, `\`, `/`))

		if 에러 := F실행경로_추가(임시파일경로); 에러 != nil {
			t.Fatal(에러)
		}

		if 개수 := strings.Count(os.Getenv("PATH"), "Windows"); 개수 != 1 {
			t.Errorf("중복 추가됨(횟수=%d) : %s", 개수, os.Getenv("PATH"))
		}
	})

	t.Run("대소문자_차이도_동일_경로로_판정한다", func(t *testing.T) {
		t.Setenv("PATH", `C:\Windows;`+strings.ToUpper(임시디렉토리))

		if 에러 := F실행경로_추가(임시파일경로); 에러 != nil {
			t.Fatal(에러)
		}

		if 개수 := strings.Count(strings.ToLower(os.Getenv("PATH")), strings.ToLower(임시디렉토리)); 개수 != 1 {
			t.Errorf("중복 추가됨(횟수=%d) : %s", 개수, os.Getenv("PATH"))
		}
	})
}
