package lib

import (
	"math"
	"strconv"
	"strings"
)

func F2쉼표_구분_문자열[T T숫자](값 T) string {
	var 문자열 string

	switch 변환값 := any(값).(type) {
	case float32:
		문자열 = strconv.FormatFloat(float64(변환값), 'f', -1, 32)
	case float64:
		문자열 = strconv.FormatFloat(변환값, 'f', -1, 64)
	default:
		문자열 = strconv.FormatInt(int64(값), 10)
	}

	if 실수값 := float64(값); math.IsNaN(실수값) || math.IsInf(실수값, 0) {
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
