// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSddpVersionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *GetSddpVersionRequest
	GetClientToken() *string
}

type GetSddpVersionRequest struct {
	// The idempotency parameter. **[Deprecated]**
	//
	// example:
	//
	// -
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
}

func (s GetSddpVersionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSddpVersionRequest) GoString() string {
	return s.String()
}

func (s *GetSddpVersionRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *GetSddpVersionRequest) SetClientToken(v string) *GetSddpVersionRequest {
	s.ClientToken = &v
	return s
}

func (s *GetSddpVersionRequest) Validate() error {
	return dara.Validate(s)
}
