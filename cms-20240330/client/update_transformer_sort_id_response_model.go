// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateTransformerSortIdResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateTransformerSortIdResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateTransformerSortIdResponse
	GetStatusCode() *int32
	SetBody(v *UpdateTransformerSortIdResponseBody) *UpdateTransformerSortIdResponse
	GetBody() *UpdateTransformerSortIdResponseBody
}

type UpdateTransformerSortIdResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateTransformerSortIdResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateTransformerSortIdResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateTransformerSortIdResponse) GoString() string {
	return s.String()
}

func (s *UpdateTransformerSortIdResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateTransformerSortIdResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateTransformerSortIdResponse) GetBody() *UpdateTransformerSortIdResponseBody {
	return s.Body
}

func (s *UpdateTransformerSortIdResponse) SetHeaders(v map[string]*string) *UpdateTransformerSortIdResponse {
	s.Headers = v
	return s
}

func (s *UpdateTransformerSortIdResponse) SetStatusCode(v int32) *UpdateTransformerSortIdResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateTransformerSortIdResponse) SetBody(v *UpdateTransformerSortIdResponseBody) *UpdateTransformerSortIdResponse {
	s.Body = v
	return s
}

func (s *UpdateTransformerSortIdResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
