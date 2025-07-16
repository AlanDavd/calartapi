package ports

import "github.com/alandavd/calart/calartapi/internal/domain"

type AlertPublisher interface {
	Publish(alert domain.Alert)
}
