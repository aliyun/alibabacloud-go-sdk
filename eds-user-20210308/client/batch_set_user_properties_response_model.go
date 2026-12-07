// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchSetUserPropertiesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *BatchSetUserPropertiesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *BatchSetUserPropertiesResponse
	GetStatusCode() *int32
	SetBody(v *BatchSetUserPropertiesResponseBody) *BatchSetUserPropertiesResponse
	GetBody() *BatchSetUserPropertiesResponseBody
}

type BatchSetUserPropertiesResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchSetUserPropertiesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchSetUserPropertiesResponse) String() string {
	return dara.Prettify(s)
}

func (s BatchSetUserPropertiesResponse) GoString() string {
	return s.String()
}

func (s *BatchSetUserPropertiesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *BatchSetUserPropertiesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *BatchSetUserPropertiesResponse) GetBody() *BatchSetUserPropertiesResponseBody {
	return s.Body
}

func (s *BatchSetUserPropertiesResponse) SetHeaders(v map[string]*string) *BatchSetUserPropertiesResponse {
	s.Headers = v
	return s
}

func (s *BatchSetUserPropertiesResponse) SetStatusCode(v int32) *BatchSetUserPropertiesResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchSetUserPropertiesResponse) SetBody(v *BatchSetUserPropertiesResponseBody) *BatchSetUserPropertiesResponse {
	s.Body = v
	return s
}

func (s *BatchSetUserPropertiesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
