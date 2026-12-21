// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDataSourceTableResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateDataSourceTableResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateDataSourceTableResponse
	GetStatusCode() *int32
	SetBody(v *CreateDataSourceTableResponseBody) *CreateDataSourceTableResponse
	GetBody() *CreateDataSourceTableResponseBody
}

type CreateDataSourceTableResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateDataSourceTableResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateDataSourceTableResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateDataSourceTableResponse) GoString() string {
	return s.String()
}

func (s *CreateDataSourceTableResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateDataSourceTableResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateDataSourceTableResponse) GetBody() *CreateDataSourceTableResponseBody {
	return s.Body
}

func (s *CreateDataSourceTableResponse) SetHeaders(v map[string]*string) *CreateDataSourceTableResponse {
	s.Headers = v
	return s
}

func (s *CreateDataSourceTableResponse) SetStatusCode(v int32) *CreateDataSourceTableResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateDataSourceTableResponse) SetBody(v *CreateDataSourceTableResponseBody) *CreateDataSourceTableResponse {
	s.Body = v
	return s
}

func (s *CreateDataSourceTableResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
