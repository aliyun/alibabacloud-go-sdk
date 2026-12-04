// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMaterializedViewJobInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListMaterializedViewJobInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListMaterializedViewJobInfoResponse
	GetStatusCode() *int32
	SetBody(v *ListMaterializedViewJobInfoResponseBody) *ListMaterializedViewJobInfoResponse
	GetBody() *ListMaterializedViewJobInfoResponseBody
}

type ListMaterializedViewJobInfoResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListMaterializedViewJobInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListMaterializedViewJobInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s ListMaterializedViewJobInfoResponse) GoString() string {
	return s.String()
}

func (s *ListMaterializedViewJobInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListMaterializedViewJobInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListMaterializedViewJobInfoResponse) GetBody() *ListMaterializedViewJobInfoResponseBody {
	return s.Body
}

func (s *ListMaterializedViewJobInfoResponse) SetHeaders(v map[string]*string) *ListMaterializedViewJobInfoResponse {
	s.Headers = v
	return s
}

func (s *ListMaterializedViewJobInfoResponse) SetStatusCode(v int32) *ListMaterializedViewJobInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *ListMaterializedViewJobInfoResponse) SetBody(v *ListMaterializedViewJobInfoResponseBody) *ListMaterializedViewJobInfoResponse {
	s.Body = v
	return s
}

func (s *ListMaterializedViewJobInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
