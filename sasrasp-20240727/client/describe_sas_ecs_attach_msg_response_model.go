// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasEcsAttachMsgResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeSasEcsAttachMsgResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeSasEcsAttachMsgResponse
	GetStatusCode() *int32
	SetBody(v *DescribeSasEcsAttachMsgResponseBody) *DescribeSasEcsAttachMsgResponse
	GetBody() *DescribeSasEcsAttachMsgResponseBody
}

type DescribeSasEcsAttachMsgResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeSasEcsAttachMsgResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeSasEcsAttachMsgResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasEcsAttachMsgResponse) GoString() string {
	return s.String()
}

func (s *DescribeSasEcsAttachMsgResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeSasEcsAttachMsgResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeSasEcsAttachMsgResponse) GetBody() *DescribeSasEcsAttachMsgResponseBody {
	return s.Body
}

func (s *DescribeSasEcsAttachMsgResponse) SetHeaders(v map[string]*string) *DescribeSasEcsAttachMsgResponse {
	s.Headers = v
	return s
}

func (s *DescribeSasEcsAttachMsgResponse) SetStatusCode(v int32) *DescribeSasEcsAttachMsgResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeSasEcsAttachMsgResponse) SetBody(v *DescribeSasEcsAttachMsgResponseBody) *DescribeSasEcsAttachMsgResponse {
	s.Body = v
	return s
}

func (s *DescribeSasEcsAttachMsgResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
