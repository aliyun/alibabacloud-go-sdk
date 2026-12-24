// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRefreshTableStorageRequest interface {
	dara.Model
	String() string
	GoString() string
}

type RefreshTableStorageRequest struct {
}

func (s RefreshTableStorageRequest) String() string {
	return dara.Prettify(s)
}

func (s RefreshTableStorageRequest) GoString() string {
	return s.String()
}

func (s *RefreshTableStorageRequest) Validate() error {
	return dara.Validate(s)
}
