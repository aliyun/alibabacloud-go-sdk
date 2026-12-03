// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateBlindWatermarkBucketResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateBlindWatermarkBucketResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateBlindWatermarkBucketResponse
	GetStatusCode() *int32
	SetBody(v *CreateBlindWatermarkBucketResponseBody) *CreateBlindWatermarkBucketResponse
	GetBody() *CreateBlindWatermarkBucketResponseBody
}

type CreateBlindWatermarkBucketResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateBlindWatermarkBucketResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateBlindWatermarkBucketResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateBlindWatermarkBucketResponse) GoString() string {
	return s.String()
}

func (s *CreateBlindWatermarkBucketResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateBlindWatermarkBucketResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateBlindWatermarkBucketResponse) GetBody() *CreateBlindWatermarkBucketResponseBody {
	return s.Body
}

func (s *CreateBlindWatermarkBucketResponse) SetHeaders(v map[string]*string) *CreateBlindWatermarkBucketResponse {
	s.Headers = v
	return s
}

func (s *CreateBlindWatermarkBucketResponse) SetStatusCode(v int32) *CreateBlindWatermarkBucketResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateBlindWatermarkBucketResponse) SetBody(v *CreateBlindWatermarkBucketResponseBody) *CreateBlindWatermarkBucketResponse {
	s.Body = v
	return s
}

func (s *CreateBlindWatermarkBucketResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
