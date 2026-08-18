// 企业在线考试系统服务入口。
package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"exam-system/internal/config"
	"exam-system/internal/handler"
	"exam-system/internal/service"
	"exam-system/internal/store"
	"exam-system/pkg/logger"
)

func main() {
	cfg := config.Load()
	log := logger.New(os.Stdout, logger.InfoLevel)

	// 初始化存储层
	st, err := store.New(cfg.DataDir)
	if err != nil {
		log.Error("初始化存储层失败", "error", err)
		os.Exit(1)
	}

	// 初始化业务服务
	authSvc := service.NewAuthService(st, cfg.Secret, cfg.TokenTTL)
	questionSvc := service.NewQuestionService(st)
	paperSvc := service.NewPaperService(st)
	gradeSvc := service.NewGradeService(st)
	examSvc := service.NewExamService(st, paperSvc, gradeSvc)
	statSvc := service.NewStatisticService(st)
	exportSvc := service.NewExportService(st, cfg.DataDir)

	// 写入示例数据（仅首次启动）
	if err := seedData(st, authSvc); err != nil {
		log.Error("初始化示例数据失败", "error", err)
		os.Exit(1)
	}

	// 初始化处理器与路由
	mid := handler.NewMiddleware(authSvc, log)
	authH := handler.NewAuthHandler(authSvc)
	questionH := handler.NewQuestionHandler(questionSvc)
	paperH := handler.NewPaperHandler(paperSvc)
	examH := handler.NewExamHandler(examSvc)
	statH := handler.NewStatisticHandler(statSvc)
	exportH := handler.NewExportHandler(exportSvc)
	healthH := handler.NewHealthHandler(func() bool { return true })

	router := handler.NewRouter(mid, authH, questionH, paperH, examH, statH, exportH, healthH)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router.Handler(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info("服务启动", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("服务异常退出", "error", err)
			os.Exit(1)
		}
	}()

	// 优雅关闭：监听 SIGINT / SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("收到退出信号，开始优雅关闭")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("优雅关闭失败", "error", err)
	}
	log.Info("服务已关闭")
}
