// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchDeleteUserPropertiesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *BatchDeleteUserPropertiesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *BatchDeleteUserPropertiesResponse
	GetStatusCode() *int32
	SetBody(v *BatchDeleteUserPropertiesResponseBody) *BatchDeleteUserPropertiesResponse
	GetBody() *BatchDeleteUserPropertiesResponseBody
}

type BatchDeleteUserPropertiesResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchDeleteUserPropertiesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchDeleteUserPropertiesResponse) String() string {
	return dara.Prettify(s)
}

func (s BatchDeleteUserPropertiesResponse) GoString() string {
	return s.String()
}

func (s *BatchDeleteUserPropertiesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *BatchDeleteUserPropertiesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *BatchDeleteUserPropertiesResponse) GetBody() *BatchDeleteUserPropertiesResponseBody {
	return s.Body
}

func (s *BatchDeleteUserPropertiesResponse) SetHeaders(v map[string]*string) *BatchDeleteUserPropertiesResponse {
	s.Headers = v
	return s
}

func (s *BatchDeleteUserPropertiesResponse) SetStatusCode(v int32) *BatchDeleteUserPropertiesResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchDeleteUserPropertiesResponse) SetBody(v *BatchDeleteUserPropertiesResponseBody) *BatchDeleteUserPropertiesResponse {
	s.Body = v
	return s
}

func (s *BatchDeleteUserPropertiesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
