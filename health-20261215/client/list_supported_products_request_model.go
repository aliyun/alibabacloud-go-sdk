// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSupportedProductsRequest interface {
	dara.Model
	String() string
	GoString() string
}

type ListSupportedProductsRequest struct {
}

func (s ListSupportedProductsRequest) String() string {
	return dara.Prettify(s)
}

func (s ListSupportedProductsRequest) GoString() string {
	return s.String()
}

func (s *ListSupportedProductsRequest) Validate() error {
	return dara.Validate(s)
}
