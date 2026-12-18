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
		fmt.Fprintf(os.Stderr, "appointment_reminder: %v\n", err)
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

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.DB, logger)
	if err != nil {
		return err
	}
	defer pool.Close()

	baseRepo := database.NewBaseRepository(pool)
	appointmentRepo := repositories.NewAppointmentRepository(baseRepo)

	client := vkClient.NewClient(&cfg.VK, logger)
	tmpl := templates.New()
	base := services.NewBaseService(logger, client, &cfg.VK, tmpl)
	reminder := services.NewAppointmentReminderService(base, appointmentRepo, &cfg.Service)

	targetDay := services.TomorrowIn(time.Now(), loc)
	logger.Info(fmt.Sprintf(
		"appointment_reminder: target day %s (%s)",
		targetDay.Format("2006-01-02"), loc.String(),
	))

	result, err := reminder.RunVisitReminders(ctx, targetDay)
	if err != nil {
		return err
	}

	msg := fmt.Sprintf(
		"appointment_reminder done: day=%s found=%d sent=%d failed=%d skipped=%d",
		result.Day.Format("2006-01-02"), result.Found, result.Sent, result.Failed, result.Skipped,
	)
	logger.Info(msg)
	fmt.Println(msg)

	if result.Failed > 0 {
		return fmt.Errorf("%d reminders failed", result.Failed)
	}
	return nil
}
