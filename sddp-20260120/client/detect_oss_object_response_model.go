// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDetectOssObjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DetectOssObjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DetectOssObjectResponse
	GetStatusCode() *int32
	SetBody(v *DetectOssObjectResponseBody) *DetectOssObjectResponse
	GetBody() *DetectOssObjectResponseBody
}

type DetectOssObjectResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DetectOssObjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DetectOssObjectResponse) String() string {
	return dara.Prettify(s)
}

func (s DetectOssObjectResponse) GoString() string {
	return s.String()
}

func (s *DetectOssObjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DetectOssObjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DetectOssObjectResponse) GetBody() *DetectOssObjectResponseBody {
	return s.Body
}

func (s *DetectOssObjectResponse) SetHeaders(v map[string]*string) *DetectOssObjectResponse {
	s.Headers = v
	return s
}

func (s *DetectOssObjectResponse) SetStatusCode(v int32) *DetectOssObjectResponse {
	s.StatusCode = &v
	return s
}

func (s *DetectOssObjectResponse) SetBody(v *DetectOssObjectResponseBody) *DetectOssObjectResponse {
	s.Body = v
	return s
}

func (s *DetectOssObjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
