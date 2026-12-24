// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpGetBucketInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpGetBucketInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpGetBucketInfoResponse
	GetStatusCode() *int32
	SetBody(v *SddpGetBucketInfoResponseBody) *SddpGetBucketInfoResponse
	GetBody() *SddpGetBucketInfoResponseBody
}

type SddpGetBucketInfoResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpGetBucketInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpGetBucketInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpGetBucketInfoResponse) GoString() string {
	return s.String()
}

func (s *SddpGetBucketInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpGetBucketInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpGetBucketInfoResponse) GetBody() *SddpGetBucketInfoResponseBody {
	return s.Body
}

func (s *SddpGetBucketInfoResponse) SetHeaders(v map[string]*string) *SddpGetBucketInfoResponse {
	s.Headers = v
	return s
}

func (s *SddpGetBucketInfoResponse) SetStatusCode(v int32) *SddpGetBucketInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpGetBucketInfoResponse) SetBody(v *SddpGetBucketInfoResponseBody) *SddpGetBucketInfoResponse {
	s.Body = v
	return s
}

func (s *SddpGetBucketInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
