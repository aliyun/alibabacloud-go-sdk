// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAutoMvProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateAutoMvProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateAutoMvProjectResponse
	GetStatusCode() *int32
	SetBody(v *UpdateAutoMvProjectResponseBody) *UpdateAutoMvProjectResponse
	GetBody() *UpdateAutoMvProjectResponseBody
}

type UpdateAutoMvProjectResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateAutoMvProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateAutoMvProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateAutoMvProjectResponse) GoString() string {
	return s.String()
}

func (s *UpdateAutoMvProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateAutoMvProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateAutoMvProjectResponse) GetBody() *UpdateAutoMvProjectResponseBody {
	return s.Body
}

func (s *UpdateAutoMvProjectResponse) SetHeaders(v map[string]*string) *UpdateAutoMvProjectResponse {
	s.Headers = v
	return s
}

func (s *UpdateAutoMvProjectResponse) SetStatusCode(v int32) *UpdateAutoMvProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateAutoMvProjectResponse) SetBody(v *UpdateAutoMvProjectResponseBody) *UpdateAutoMvProjectResponse {
	s.Body = v
	return s
}

func (s *UpdateAutoMvProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
