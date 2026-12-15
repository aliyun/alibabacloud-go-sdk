// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDataIngestionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetDataIngestionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetDataIngestionResponse
	GetStatusCode() *int32
	SetBody(v *GetDataIngestionResponseBody) *GetDataIngestionResponse
	GetBody() *GetDataIngestionResponseBody
}

type GetDataIngestionResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetDataIngestionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetDataIngestionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetDataIngestionResponse) GoString() string {
	return s.String()
}

func (s *GetDataIngestionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetDataIngestionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetDataIngestionResponse) GetBody() *GetDataIngestionResponseBody {
	return s.Body
}

func (s *GetDataIngestionResponse) SetHeaders(v map[string]*string) *GetDataIngestionResponse {
	s.Headers = v
	return s
}

func (s *GetDataIngestionResponse) SetStatusCode(v int32) *GetDataIngestionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetDataIngestionResponse) SetBody(v *GetDataIngestionResponseBody) *GetDataIngestionResponse {
	s.Body = v
	return s
}

func (s *GetDataIngestionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
