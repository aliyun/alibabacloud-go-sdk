// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpDetectOssObjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpDetectOssObjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpDetectOssObjectResponse
	GetStatusCode() *int32
	SetBody(v *SddpDetectOssObjectResponseBody) *SddpDetectOssObjectResponse
	GetBody() *SddpDetectOssObjectResponseBody
}

type SddpDetectOssObjectResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpDetectOssObjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpDetectOssObjectResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpDetectOssObjectResponse) GoString() string {
	return s.String()
}

func (s *SddpDetectOssObjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpDetectOssObjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpDetectOssObjectResponse) GetBody() *SddpDetectOssObjectResponseBody {
	return s.Body
}

func (s *SddpDetectOssObjectResponse) SetHeaders(v map[string]*string) *SddpDetectOssObjectResponse {
	s.Headers = v
	return s
}

func (s *SddpDetectOssObjectResponse) SetStatusCode(v int32) *SddpDetectOssObjectResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpDetectOssObjectResponse) SetBody(v *SddpDetectOssObjectResponseBody) *SddpDetectOssObjectResponse {
	s.Body = v
	return s
}

func (s *SddpDetectOssObjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
