package app

import (
	"pratice-test/config"
	"pratice-test/domain/gateway"
	"time"

	"pratice-test/usecase/attendancedatacreate"
	"pratice-test/usecase/authlogin"
	"pratice-test/usecase/authregistration"
	"pratice-test/usecase/productdatacreate"
	"pratice-test/usecase/productdatadelete"
	"pratice-test/usecase/productdataread"
	"pratice-test/usecase/productdatareadone"
	"pratice-test/usecase/productdataupdate"
	"pratice-test/usecase/typeproductdatacreate"
	"pratice-test/usecase/typeproductdatadelete"
	"pratice-test/usecase/typeproductdataread"
	"pratice-test/usecase/typeproductdatareadone"
	"pratice-test/usecase/typeproductdataupdate"

	"github.com/google/wire"
)

func ProvideGateway(cfg config.Config) *gateway.Gateway {
	return gateway.NewGateway(
		cfg.GetDatabaseDSN(),
		cfg.GetRedisAddr(),
		cfg.GetRedisPassword(),
		cfg,
	)

}

type JWTSecret string
type JWTExpiration time.Duration

func ProvideJWTSecret(cfg config.Config) JWTSecret {
	return JWTSecret(cfg.GetJWTSecret())
}

func ProvideJWTExpiration(cfg config.Config) JWTExpiration {
	return JWTExpiration(cfg.GetJWTExpiration())
}

func ProvideAuthLoginUsecase(
	outport authlogin.Outport,
	secret JWTSecret,
	expiration JWTExpiration,
) authlogin.Inport {
	return authlogin.NewUsecase(
		outport,
		string(secret),
		time.Duration(expiration),
	)
}

var UsecaseSet = wire.NewSet(
	ProvideAuthLoginUsecase,
	authregistration.NewUsecase,

	productdatacreate.NewUsecase,
	productdatareadone.NewUsecase,
	productdataread.NewUsecase,
	productdataupdate.NewUsecase,
	productdatadelete.NewUsecase,

	typeproductdatacreate.NewUsecase,
	typeproductdataread.NewUsecase,
	typeproductdatareadone.NewUsecase,
	typeproductdataupdate.NewUsecase,
	typeproductdatadelete.NewUsecase,

	attendancedatacreate.NewUsecase,
)

var GatewayBindingSet = wire.NewSet(
	ProvideGateway,

	wire.Bind(new(authlogin.Outport), new(*gateway.Gateway)),
	wire.Bind(new(authregistration.Outport), new(*gateway.Gateway)),

	wire.Bind(new(productdatacreate.Outport), new(*gateway.Gateway)),
	wire.Bind(new(productdatareadone.Outport), new(*gateway.Gateway)),
	wire.Bind(new(productdataread.Outport), new(*gateway.Gateway)),
	wire.Bind(new(productdataupdate.Outport), new(*gateway.Gateway)),
	wire.Bind(new(productdatadelete.Outport), new(*gateway.Gateway)),

	wire.Bind(new(typeproductdatacreate.Outport), new(*gateway.Gateway)),
	wire.Bind(new(typeproductdataread.Outport), new(*gateway.Gateway)),
	wire.Bind(new(typeproductdatareadone.Outport), new(*gateway.Gateway)),
	wire.Bind(new(typeproductdataupdate.Outport), new(*gateway.Gateway)),
	wire.Bind(new(typeproductdatadelete.Outport), new(*gateway.Gateway)),

	wire.Bind(new(attendancedatacreate.Outport), new(*gateway.Gateway)),
)
