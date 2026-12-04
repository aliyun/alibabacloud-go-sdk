// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListResourcePackageRequest interface {
	dara.Model
	String() string
	GoString() string
}

type ListResourcePackageRequest struct {
}

func (s ListResourcePackageRequest) String() string {
	return dara.Prettify(s)
}

func (s ListResourcePackageRequest) GoString() string {
	return s.String()
}

func (s *ListResourcePackageRequest) Validate() error {
	return dara.Validate(s)
}
