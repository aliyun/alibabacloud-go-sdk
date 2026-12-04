// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteLivyServerRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DeleteLivyServerRequest struct {
}

func (s DeleteLivyServerRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteLivyServerRequest) GoString() string {
	return s.String()
}

func (s *DeleteLivyServerRequest) Validate() error {
	return dara.Validate(s)
}
