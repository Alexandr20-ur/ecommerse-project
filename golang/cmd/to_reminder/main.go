package main

import (
	"context"
	"ecommerce/internal/config"
	"ecommerce/internal/vk/repositories"
	"ecommerce/internal/vk/services"
	"ecommerce/pkg/database"
	mylog "ecommerce/pkg/log"
	vkClient "ecommerce/pkg/vk/client"
	"ecommerce/pkg/vk/templates"
	"fmt"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "to_reminder: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	logger, err := mylog.New("app.log")
	if err != nil {
		return err
	}
	defer logger.Close()

	cfg, err := config.NewConfig(logger)
	if err != nil {
		return err
	}

	loc, err := services.LoadReminderLocation()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.DB, logger)
	if err != nil {
		return err
	}
	defer pool.Close()

	baseRepo := database.NewBaseRepository(pool)
	reminderRepo := repositories.NewReminderRepository(baseRepo)

	client := vkClient.NewClient(&cfg.VK, logger)
	tmpl := templates.New()
	base := services.NewBaseService(logger, client, &cfg.VK, tmpl)
	svc := services.NewTOReminderService(base, reminderRepo, &cfg.Service)

	today := services.TodayIn(time.Now(), loc)
	logger.Info(fmt.Sprintf("to_reminder: today %s (%s)", today.Format("2006-01-02"), loc.String()))

	result, err := svc.RunDueReminders(ctx, today)
	if err != nil {
		return err
	}

	msg := fmt.Sprintf(
		"to_reminder done: day=%s ensured=%d found=%d sent=%d failed=%d skipped=%d rescheduled=%d",
		result.Day.Format("2006-01-02"),
		result.Ensured, result.Found, result.Sent, result.Failed, result.Skipped, result.Rescheduled,
	)
	logger.Info(msg)
	fmt.Println(msg)

	if result.Failed > 0 {
		return fmt.Errorf("%d TO reminders failed", result.Failed)
	}
	return nil
}
