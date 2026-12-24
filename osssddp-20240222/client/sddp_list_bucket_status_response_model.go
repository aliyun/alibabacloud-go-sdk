// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpListBucketStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpListBucketStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpListBucketStatusResponse
	GetStatusCode() *int32
	SetBody(v *SddpListBucketStatusResponseBody) *SddpListBucketStatusResponse
	GetBody() *SddpListBucketStatusResponseBody
}

type SddpListBucketStatusResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpListBucketStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpListBucketStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpListBucketStatusResponse) GoString() string {
	return s.String()
}

func (s *SddpListBucketStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpListBucketStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpListBucketStatusResponse) GetBody() *SddpListBucketStatusResponseBody {
	return s.Body
}

func (s *SddpListBucketStatusResponse) SetHeaders(v map[string]*string) *SddpListBucketStatusResponse {
	s.Headers = v
	return s
}

func (s *SddpListBucketStatusResponse) SetStatusCode(v int32) *SddpListBucketStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpListBucketStatusResponse) SetBody(v *SddpListBucketStatusResponseBody) *SddpListBucketStatusResponse {
	s.Body = v
	return s
}

func (s *SddpListBucketStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
