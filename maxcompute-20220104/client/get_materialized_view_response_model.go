// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMaterializedViewResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetMaterializedViewResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetMaterializedViewResponse
	GetStatusCode() *int32
	SetBody(v *GetMaterializedViewResponseBody) *GetMaterializedViewResponse
	GetBody() *GetMaterializedViewResponseBody
}

type GetMaterializedViewResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetMaterializedViewResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetMaterializedViewResponse) String() string {
	return dara.Prettify(s)
}

func (s GetMaterializedViewResponse) GoString() string {
	return s.String()
}

func (s *GetMaterializedViewResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetMaterializedViewResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetMaterializedViewResponse) GetBody() *GetMaterializedViewResponseBody {
	return s.Body
}

func (s *GetMaterializedViewResponse) SetHeaders(v map[string]*string) *GetMaterializedViewResponse {
	s.Headers = v
	return s
}

func (s *GetMaterializedViewResponse) SetStatusCode(v int32) *GetMaterializedViewResponse {
	s.StatusCode = &v
	return s
}

func (s *GetMaterializedViewResponse) SetBody(v *GetMaterializedViewResponseBody) *GetMaterializedViewResponse {
	s.Body = v
	return s
}

func (s *GetMaterializedViewResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
