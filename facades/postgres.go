package facades

import (
	"fmt"

	"github.com/rusmanplatd/goravelframework/contracts/database/driver"

	postgres "github.com/rusmanplatd/goravelpostgres"
)

func Postgres(connection string) (driver.Driver, error) {
	if postgres.App == nil {
		return nil, fmt.Errorf("please register postgres service provider")
	}

	instance, err := postgres.App.MakeWith(postgres.Binding, map[string]any{
		"connection": connection,
	})
	if err != nil {
		return nil, err
	}

	return instance.(*postgres.Postgres), nil
}
