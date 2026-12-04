// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteMaterializedViewResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteMaterializedViewResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteMaterializedViewResponse
	GetStatusCode() *int32
	SetBody(v *DeleteMaterializedViewResponseBody) *DeleteMaterializedViewResponse
	GetBody() *DeleteMaterializedViewResponseBody
}

type DeleteMaterializedViewResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteMaterializedViewResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteMaterializedViewResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteMaterializedViewResponse) GoString() string {
	return s.String()
}

func (s *DeleteMaterializedViewResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteMaterializedViewResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteMaterializedViewResponse) GetBody() *DeleteMaterializedViewResponseBody {
	return s.Body
}

func (s *DeleteMaterializedViewResponse) SetHeaders(v map[string]*string) *DeleteMaterializedViewResponse {
	s.Headers = v
	return s
}

func (s *DeleteMaterializedViewResponse) SetStatusCode(v int32) *DeleteMaterializedViewResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteMaterializedViewResponse) SetBody(v *DeleteMaterializedViewResponseBody) *DeleteMaterializedViewResponse {
	s.Body = v
	return s
}

func (s *DeleteMaterializedViewResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
