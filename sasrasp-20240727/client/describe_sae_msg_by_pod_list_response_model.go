// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSaeMsgByPodListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSaeMsgByPodListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSaeMsgByPodListResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSaeMsgByPodListResponseBody) *DescribeSaeMsgByPodListResponse
	GetBody() *DescribeSaeMsgByPodListResponseBody
}

type DescribeSaeMsgByPodListResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSaeMsgByPodListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSaeMsgByPodListResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSaeMsgByPodListResponse) GoString() string {
	return s.String()
}

func (s *DescribeSaeMsgByPodListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSaeMsgByPodListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSaeMsgByPodListResponse) GetBody() *DescribeSaeMsgByPodListResponseBody {
	return s.Body
}

func (s *DescribeSaeMsgByPodListResponse) SetHeaders(v map[string]*string) *DescribeSaeMsgByPodListResponse {
	s.Headers = v
	return s
}

func (s *DescribeSaeMsgByPodListResponse) SetStatusCode(v int32) *DescribeSaeMsgByPodListResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSaeMsgByPodListResponse) SetBody(v *DescribeSaeMsgByPodListResponseBody) *DescribeSaeMsgByPodListResponse {
	s.Body = v
	return s
}

func (s *DescribeSaeMsgByPodListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
