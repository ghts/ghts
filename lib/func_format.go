package lib

import (
	"math"
	"strconv"
	"strings"
)

func F2쉼표_구분_문자열[T T숫자](값 T) string {
	switch 확인값 := any(값).(type) {
	case float32:
		return f쉼표_구분_실수(float64(확인값))
	case float64:
		return f쉼표_구분_실수(확인값)
	default: // 정수형(T정수)은 float64를 거치지 않고 직접 처리해서 정밀도 유지.
		return FormatInt(int64(값), 3, ',')
	}
}

func FormatInt(n int64, groupSize int, grouping byte) string {
	if groupSize < 1 {
		groupSize = 3
	}

	return f쉼표_붙이기(strconv.FormatInt(n, 10), groupSize, grouping)
}

func f쉼표_구분_실수(실수값 float64) string {
	// 소수점 이하 숫자가 있으면 정수부에만 쉼표를 붙이고 소수점 이하는 그대로 남긴다.
	if 문자열 := strconv.FormatFloat(실수값, 'f', -1, 64); math.IsNaN(실수값) || math.IsInf(실수값, 0) {
		return 문자열 // "NaN", "+Inf", "-Inf" 그대로
	} else if 정수부, 소수부, 찾음 := strings.Cut(문자열, "."); !찾음 {
		return f쉼표_붙이기(정수부, 3, ',')
	} else {
		return f쉼표_붙이기(정수부, 3, ',') + "." + 소수부
	}
}

func f쉼표_붙이기(in string, groupSize int, grouping byte) string {
	numOfDigits := len(in)
	if strings.HasPrefix(in, "-") {
		numOfDigits-- // 첫 번째 문자는 '-' 부호(숫자 아님)
	}
	numOfCommas := (numOfDigits - 1) / groupSize

	out := make([]byte, len(in)+numOfCommas)
	if strings.HasPrefix(in, "-") {
		in, out[0] = in[1:], '-'
	}

	for i, j, k := len(in)-1, len(out)-1, 0; ; i, j = i-1, j-1 {
		out[j] = in[i]
		if i == 0 {
			return string(out)
		}
		if k++; k == groupSize {
			j, k = j-1, 0
			out[j] = grouping
		}
	}
}
