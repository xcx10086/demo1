// Package main 服务入口：装配依赖并启动 HTTP 服务。
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"meeting-room/internal/handler"
	"meeting-room/internal/infra"
	"meeting-room/internal/repository"
	"meeting-room/internal/usecase"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP 监听地址")
	dsn := flag.String("dsn", "meeting.db", "SQLite 数据库文件")
	flag.Parse()

	db, err := infra.NewDB(*dsn)
	if err != nil {
		log.Fatalf("init db: %v", err)
	}

	roomRepo := repository.NewRoomRepo(db)
	bookingRepo := repository.NewBookingRepo(db)
	locks := infra.NewMemoryLock()

	roomUC := usecase.NewRoomUseCase(roomRepo, bookingRepo)
	bookingUC := usecase.NewBookingUseCase(roomRepo, bookingRepo, locks)

	r := handler.Router(roomUC, bookingUC)

	fmt.Fprintf(os.Stderr, "meeting-room server listening on %s (db=%s)\n", *addr, *dsn)
	if err := r.Run(*addr); err != nil {
		log.Fatalf("server exit: %v", err)
	}
}
