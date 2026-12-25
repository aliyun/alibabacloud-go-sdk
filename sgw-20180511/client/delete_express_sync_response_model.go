// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteExpressSyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteExpressSyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteExpressSyncResponse
	GetStatusCode() *int32
	SetBody(v *DeleteExpressSyncResponseBody) *DeleteExpressSyncResponse
	GetBody() *DeleteExpressSyncResponseBody
}

type DeleteExpressSyncResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteExpressSyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteExpressSyncResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteExpressSyncResponse) GoString() string {
	return s.String()
}

func (s *DeleteExpressSyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteExpressSyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteExpressSyncResponse) GetBody() *DeleteExpressSyncResponseBody {
	return s.Body
}

func (s *DeleteExpressSyncResponse) SetHeaders(v map[string]*string) *DeleteExpressSyncResponse {
	s.Headers = v
	return s
}

func (s *DeleteExpressSyncResponse) SetStatusCode(v int32) *DeleteExpressSyncResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteExpressSyncResponse) SetBody(v *DeleteExpressSyncResponseBody) *DeleteExpressSyncResponse {
	s.Body = v
	return s
}

func (s *DeleteExpressSyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
