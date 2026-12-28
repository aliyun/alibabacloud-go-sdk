// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVpcRelatedTransitRouterAttachmentsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListVpcRelatedTransitRouterAttachmentsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListVpcRelatedTransitRouterAttachmentsResponse
	GetStatusCode() *int32
	SetBody(v *ListVpcRelatedTransitRouterAttachmentsResponseBody) *ListVpcRelatedTransitRouterAttachmentsResponse
	GetBody() *ListVpcRelatedTransitRouterAttachmentsResponseBody
}

type ListVpcRelatedTransitRouterAttachmentsResponse struct {
	Headers    map[string]*string                                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListVpcRelatedTransitRouterAttachmentsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListVpcRelatedTransitRouterAttachmentsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListVpcRelatedTransitRouterAttachmentsResponse) GoString() string {
	return s.String()
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponse) GetBody() *ListVpcRelatedTransitRouterAttachmentsResponseBody {
	return s.Body
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponse) SetHeaders(v map[string]*string) *ListVpcRelatedTransitRouterAttachmentsResponse {
	s.Headers = v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponse) SetStatusCode(v int32) *ListVpcRelatedTransitRouterAttachmentsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponse) SetBody(v *ListVpcRelatedTransitRouterAttachmentsResponseBody) *ListVpcRelatedTransitRouterAttachmentsResponse {
	s.Body = v
	return s
}

func (s *ListVpcRelatedTransitRouterAttachmentsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
