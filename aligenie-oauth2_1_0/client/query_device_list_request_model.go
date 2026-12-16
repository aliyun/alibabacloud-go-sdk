// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryDeviceListRequest interface {
	dara.Model
	String() string
	GoString() string
}

type QueryDeviceListRequest struct {
}

func (s QueryDeviceListRequest) String() string {
	return dara.Prettify(s)
}

func (s QueryDeviceListRequest) GoString() string {
	return s.String()
}

func (s *QueryDeviceListRequest) Validate() error {
	return dara.Validate(s)
}
