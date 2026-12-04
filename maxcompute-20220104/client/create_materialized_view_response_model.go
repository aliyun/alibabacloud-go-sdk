// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateMaterializedViewResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateMaterializedViewResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateMaterializedViewResponse
	GetStatusCode() *int32
	SetBody(v *CreateMaterializedViewResponseBody) *CreateMaterializedViewResponse
	GetBody() *CreateMaterializedViewResponseBody
}

type CreateMaterializedViewResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateMaterializedViewResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateMaterializedViewResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateMaterializedViewResponse) GoString() string {
	return s.String()
}

func (s *CreateMaterializedViewResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateMaterializedViewResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateMaterializedViewResponse) GetBody() *CreateMaterializedViewResponseBody {
	return s.Body
}

func (s *CreateMaterializedViewResponse) SetHeaders(v map[string]*string) *CreateMaterializedViewResponse {
	s.Headers = v
	return s
}

func (s *CreateMaterializedViewResponse) SetStatusCode(v int32) *CreateMaterializedViewResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateMaterializedViewResponse) SetBody(v *CreateMaterializedViewResponseBody) *CreateMaterializedViewResponse {
	s.Body = v
	return s
}

func (s *CreateMaterializedViewResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
