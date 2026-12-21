// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasAttachRecordsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSasAttachRecordsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSasAttachRecordsResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSasAttachRecordsResponseBody) *DescribeSasAttachRecordsResponse
	GetBody() *DescribeSasAttachRecordsResponseBody
}

type DescribeSasAttachRecordsResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSasAttachRecordsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSasAttachRecordsResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasAttachRecordsResponse) GoString() string {
	return s.String()
}

func (s *DescribeSasAttachRecordsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSasAttachRecordsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSasAttachRecordsResponse) GetBody() *DescribeSasAttachRecordsResponseBody {
	return s.Body
}

func (s *DescribeSasAttachRecordsResponse) SetHeaders(v map[string]*string) *DescribeSasAttachRecordsResponse {
	s.Headers = v
	return s
}

func (s *DescribeSasAttachRecordsResponse) SetStatusCode(v int32) *DescribeSasAttachRecordsResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSasAttachRecordsResponse) SetBody(v *DescribeSasAttachRecordsResponseBody) *DescribeSasAttachRecordsResponse {
	s.Body = v
	return s
}

func (s *DescribeSasAttachRecordsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
