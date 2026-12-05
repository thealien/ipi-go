package ipinfo

import "errors"

var (
	ErrInvalidIP  = errors.New("invalid ip address")
	ErrReservedIP = errors.New("ip address is reserved")
)
