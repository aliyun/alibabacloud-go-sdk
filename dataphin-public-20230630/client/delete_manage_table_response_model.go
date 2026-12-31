// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteManageTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteManageTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteManageTableResponse
	GetStatusCode() *int32
	SetBody(v *DeleteManageTableResponseBody) *DeleteManageTableResponse
	GetBody() *DeleteManageTableResponseBody
}

type DeleteManageTableResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteManageTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteManageTableResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteManageTableResponse) GoString() string {
	return s.String()
}

func (s *DeleteManageTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteManageTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteManageTableResponse) GetBody() *DeleteManageTableResponseBody {
	return s.Body
}

func (s *DeleteManageTableResponse) SetHeaders(v map[string]*string) *DeleteManageTableResponse {
	s.Headers = v
	return s
}

func (s *DeleteManageTableResponse) SetStatusCode(v int32) *DeleteManageTableResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteManageTableResponse) SetBody(v *DeleteManageTableResponseBody) *DeleteManageTableResponse {
	s.Body = v
	return s
}

func (s *DeleteManageTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
