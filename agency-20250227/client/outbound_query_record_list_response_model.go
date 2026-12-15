// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOutboundQueryRecordListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *OutboundQueryRecordListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *OutboundQueryRecordListResponse
	GetStatusCode() *int32
	SetBody(v *OutboundQueryRecordListResponseBody) *OutboundQueryRecordListResponse
	GetBody() *OutboundQueryRecordListResponseBody
}

type OutboundQueryRecordListResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OutboundQueryRecordListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OutboundQueryRecordListResponse) String() string {
	return dara.Prettify(s)
}

func (s OutboundQueryRecordListResponse) GoString() string {
	return s.String()
}

func (s *OutboundQueryRecordListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *OutboundQueryRecordListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *OutboundQueryRecordListResponse) GetBody() *OutboundQueryRecordListResponseBody {
	return s.Body
}

func (s *OutboundQueryRecordListResponse) SetHeaders(v map[string]*string) *OutboundQueryRecordListResponse {
	s.Headers = v
	return s
}

func (s *OutboundQueryRecordListResponse) SetStatusCode(v int32) *OutboundQueryRecordListResponse {
	s.StatusCode = &v
	return s
}

func (s *OutboundQueryRecordListResponse) SetBody(v *OutboundQueryRecordListResponseBody) *OutboundQueryRecordListResponse {
	s.Body = v
	return s
}

func (s *OutboundQueryRecordListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
