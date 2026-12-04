// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSchemaRequest interface {
	dara.Model
	String() string
	GoString() string
}

type DeleteSchemaRequest struct {
}

func (s DeleteSchemaRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteSchemaRequest) GoString() string {
	return s.String()
}

func (s *DeleteSchemaRequest) Validate() error {
	return dara.Validate(s)
}
