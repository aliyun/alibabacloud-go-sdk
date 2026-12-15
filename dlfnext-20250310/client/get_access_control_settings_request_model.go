// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAccessControlSettingsRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetAccessControlSettingsRequest struct {
}

func (s GetAccessControlSettingsRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAccessControlSettingsRequest) GoString() string {
	return s.String()
}

func (s *GetAccessControlSettingsRequest) Validate() error {
	return dara.Validate(s)
}
