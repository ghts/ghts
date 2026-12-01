@echo off
REM !! 중요 : 이 화일은 반드시 ANSI(CP949) 인코딩으로 저장해야 합니다.
REM UTF-8로 저장하면 cmd.exe가 한글을 잘못 해석해 실행 오류가 발생합니다. !!
REM =====================================================
REM DLL32(32비트) 테스트 실행 스크립트.
REM
REM XingAPI.dll이 32비트 전용이라 테스트 바이너리도 32비트로
REM 컴파일해야 하므로 GOARCH=386을 지정한다.
REM 64비트 Windows에서는 32비트 바이너리가 WOW64로 실행된다.
REM
REM 사용법 : 이 화일을 실행하면 됨. (GOARCH=386 go test와 동일)
REM =====================================================

SET GOARCH=386

call "%~dp0set_environmental_variables.bat"

REM dll32 모듈은 cgo 미사용. (dll32_xing.exe 빌드와 동일하게 CGO 비활성화)
SET CGO_ENABLED=0

REM 로그인 설정 화일.
IF NOT DEFINED XING_CONFIG_FILE (
    SET XING_CONFIG_FILE=%~dp0..\xing_config.ini
)

cd /d "%~dp0.."

go test -v ./xing/dll32/...