// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInventoryFileUploadSignatureResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeInventoryFileUploadSignatureResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeInventoryFileUploadSignatureResponse
	GetStatusCode() *int32
	SetBody(v *DescribeInventoryFileUploadSignatureResponseBody) *DescribeInventoryFileUploadSignatureResponse
	GetBody() *DescribeInventoryFileUploadSignatureResponseBody
}

type DescribeInventoryFileUploadSignatureResponse struct {
	Headers    map[string]*string                                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeInventoryFileUploadSignatureResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeInventoryFileUploadSignatureResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeInventoryFileUploadSignatureResponse) GoString() string {
	return s.String()
}

func (s *DescribeInventoryFileUploadSignatureResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeInventoryFileUploadSignatureResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeInventoryFileUploadSignatureResponse) GetBody() *DescribeInventoryFileUploadSignatureResponseBody {
	return s.Body
}

func (s *DescribeInventoryFileUploadSignatureResponse) SetHeaders(v map[string]*string) *DescribeInventoryFileUploadSignatureResponse {
	s.Headers = v
	return s
}

func (s *DescribeInventoryFileUploadSignatureResponse) SetStatusCode(v int32) *DescribeInventoryFileUploadSignatureResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeInventoryFileUploadSignatureResponse) SetBody(v *DescribeInventoryFileUploadSignatureResponseBody) *DescribeInventoryFileUploadSignatureResponse {
	s.Body = v
	return s
}

func (s *DescribeInventoryFileUploadSignatureResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
