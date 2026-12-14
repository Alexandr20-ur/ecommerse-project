//go:build wireinject

package app

import (
	"ecommerce/internal/auth"
	"ecommerce/internal/config"
	"ecommerce/internal/jwt"
	"ecommerce/internal/product"
	"ecommerce/internal/vk"
	"ecommerce/pkg/log"
	vkClient "ecommerce/pkg/vk/client"
	"ecommerce/pkg/vk/templates"

	"github.com/google/wire"
)

func initApp(
	repos *Repositories,
	cfg *config.Config,
	logger *log.Logger,
) *AppContainer {
	wire.Build(
		// 1. Провайдеры для инфраструктуры
		jwt.NewJWTManager,
		vkClient.NewClient,
		templates.New,

		// 2. Провайдеры для сервисов
		auth.NewAuthService,
		product.NewService,
		vk.NewService,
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
		wire.FieldsOf(new(*config.Config), "JWT", "VK"),
		wire.FieldsOf(new(*Repositories), "Product", "User", "VkUser", "VkCar"),
		wire.Struct(new(AppContainer), "*"),
	)

	return nil
}
