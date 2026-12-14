// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMessageTagRequest interface {
	dara.Model
	String() string
	GoString() string
}

type GetMessageTagRequest struct {
}

func (s GetMessageTagRequest) String() string {
	return dara.Prettify(s)
}

func (s GetMessageTagRequest) GoString() string {
	return s.String()
}

func (s *GetMessageTagRequest) Validate() error {
	return dara.Validate(s)
}
