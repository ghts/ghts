package db

import (
	"database/sql"
	"sync"
)

// DDL_1회_실행 : CREATE TABLE/INDEX ... IF NOT EXISTS 같은 멱등 DDL 문을 (DB 핸들별로) 1회만 실행.
func DDL_1회_실행(db *sql.DB, SQL문 string) (에러 error) {
	키 := db_DDL_키{db: db, SQL문: SQL문}

	if _, 완료됨 := ddl_완료_맵.Load(키); 완료됨 {
		return nil
	} else if _, 에러 = db.Exec(SQL문); 에러 != nil {
		return 에러 // 실패는 기록하지 않는다 — 다음 호출에서 재시도된다.
	}

	ddl_완료_맵.Store(키, true)

	return nil
}

type db_DDL_키 struct {
	db   *sql.DB
	SQL문 string
}

// ddl_완료_맵 : 성공한 (db 핸들, SQL문) 조합 기록.
var ddl_완료_맵 sync.Map
