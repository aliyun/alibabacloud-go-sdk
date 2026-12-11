// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAuditStoragePriceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeAuditStoragePriceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeAuditStoragePriceResponse
	GetStatusCode() *int32
	SetBody(v *DescribeAuditStoragePriceResponseBody) *DescribeAuditStoragePriceResponse
	GetBody() *DescribeAuditStoragePriceResponseBody
}

type DescribeAuditStoragePriceResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeAuditStoragePriceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeAuditStoragePriceResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeAuditStoragePriceResponse) GoString() string {
	return s.String()
}

func (s *DescribeAuditStoragePriceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeAuditStoragePriceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeAuditStoragePriceResponse) GetBody() *DescribeAuditStoragePriceResponseBody {
	return s.Body
}

func (s *DescribeAuditStoragePriceResponse) SetHeaders(v map[string]*string) *DescribeAuditStoragePriceResponse {
	s.Headers = v
	return s
}

func (s *DescribeAuditStoragePriceResponse) SetStatusCode(v int32) *DescribeAuditStoragePriceResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeAuditStoragePriceResponse) SetBody(v *DescribeAuditStoragePriceResponseBody) *DescribeAuditStoragePriceResponse {
	s.Body = v
	return s
}

func (s *DescribeAuditStoragePriceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
