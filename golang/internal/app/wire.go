//go:build wireinject

package app

import (
	"ecommerce/internal/auth"
	"ecommerce/internal/config"
	"ecommerce/internal/jwt"
	"ecommerce/internal/product"
	"ecommerce/internal/vk"
	"ecommerce/internal/vk/handlers"
	"ecommerce/internal/vk/services"
	"ecommerce/pkg/log"
	"ecommerce/pkg/storage"
	vkClient "ecommerce/pkg/vk/client"
	"ecommerce/pkg/vk/templates"

	"github.com/google/wire"
)

func initApp(
	repos *Repositories,
	cfg *config.Config,
	logger *log.Logger,
) (*AppContainer, error) {
	wire.Build(
		// 1. Провайдеры для инфраструктуры
		jwt.NewJWTManager,
		vkClient.NewClient,
		templates.New,
		storage.NewMinIOStorage,

		//handlers
		handlers.NewCarHandler,
		handlers.NewUserHandler,
		handlers.NewBookingHandler,
		handlers.NewAdminHandler,

		// 2. Провайдеры для сервисов
		auth.NewAuthService,
		product.NewService,
		services.NewBaseService,
		services.NewUserService,
		services.NewCarService,
		services.NewBookingService,
		services.NewAdminService,
		services.NewHomeService,
		services.NewActService,
		NewServices,

		// 3. Обработчики
		vk.NewProcessor,
		auth.NewAuthHandler,
		product.NewHandler,
		vk.NewHandler,
		newHandlers,

		// 4. Модули
		auth.NewAuthModule,
		product.NewProductModule,
		vk.NewModule,
		newModules,

		// 4. Как достать нужные поля для зависимостей
		wire.FieldsOf(new(*config.Config), "JWT", "VK", "S3", "Service"),
		wire.FieldsOf(new(*Repositories), "Product", "User", "VkUser", "VkCar", "VkSlot", "VkAppointment", "VkAct", "VkReminder"),
		wire.Bind(new(vk.MessageProcessor), new(*vk.Processor)),
		wire.Bind(new(handlers.CarHomeSender), new(*services.HomeService)),
		wire.Bind(new(handlers.HomeScreen), new(*services.HomeService)),
		wire.Bind(new(handlers.BookingHomeSender), new(*services.HomeService)),
		wire.Bind(new(handlers.UserLookup), new(*services.UserService)),
		wire.Bind(new(handlers.UserCarLookup), new(*services.CarService)),
		wire.Bind(new(handlers.BookingUserService), new(*services.UserService)),
		wire.Bind(new(handlers.BookingCarService), new(*services.CarService)),
		wire.Bind(new(handlers.BookingSlotsService), new(*services.BookingService)),
		wire.Bind(new(handlers.AdminUserService), new(*services.UserService)),
		wire.Bind(new(handlers.AdminBookingsService), new(*services.AdminService)),
		wire.Bind(new(handlers.ActCompleter), new(*services.ActService)),
		wire.Bind(new(handlers.UserActsService), new(*services.ActService)),
		wire.Bind(new(vk.ActPDFHTTP), new(*services.ActService)),
		wire.Bind(new(handlers.URLDownloader), new(*vkClient.Client)),
		wire.Bind(new(storage.ObjectStorage), new(*storage.MinIOStorage)),
		wire.Struct(new(AppContainer), "*"),
	)

	return nil, nil
}
