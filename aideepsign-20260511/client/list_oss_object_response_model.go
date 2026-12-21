// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListOssObjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListOssObjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListOssObjectResponse
	GetStatusCode() *int32
	SetBody(v *ListOssObjectResponseBody) *ListOssObjectResponse
	GetBody() *ListOssObjectResponseBody
}

type ListOssObjectResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListOssObjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListOssObjectResponse) String() string {
	return dara.Prettify(s)
}

func (s ListOssObjectResponse) GoString() string {
	return s.String()
}

func (s *ListOssObjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListOssObjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListOssObjectResponse) GetBody() *ListOssObjectResponseBody {
	return s.Body
}

func (s *ListOssObjectResponse) SetHeaders(v map[string]*string) *ListOssObjectResponse {
	s.Headers = v
	return s
}

func (s *ListOssObjectResponse) SetStatusCode(v int32) *ListOssObjectResponse {
	s.StatusCode = &v
	return s
}

func (s *ListOssObjectResponse) SetBody(v *ListOssObjectResponseBody) *ListOssObjectResponse {
	s.Body = v
	return s
}

func (s *ListOssObjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
