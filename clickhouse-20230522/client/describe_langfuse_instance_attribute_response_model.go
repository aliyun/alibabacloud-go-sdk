// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeLangfuseInstanceAttributeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DescribeLangfuseInstanceAttributeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DescribeLangfuseInstanceAttributeResponse
	GetStatusCode() *int32
	SetBody(v *DescribeLangfuseInstanceAttributeResponseBody) *DescribeLangfuseInstanceAttributeResponse
	GetBody() *DescribeLangfuseInstanceAttributeResponseBody
}

type DescribeLangfuseInstanceAttributeResponse struct {
	Headers    map[string]*string                             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DescribeLangfuseInstanceAttributeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DescribeLangfuseInstanceAttributeResponse) String() string {
	return dara.Prettify(s)
}

func (s DescribeLangfuseInstanceAttributeResponse) GoString() string {
	return s.String()
}

func (s *DescribeLangfuseInstanceAttributeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DescribeLangfuseInstanceAttributeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DescribeLangfuseInstanceAttributeResponse) GetBody() *DescribeLangfuseInstanceAttributeResponseBody {
	return s.Body
}

func (s *DescribeLangfuseInstanceAttributeResponse) SetHeaders(v map[string]*string) *DescribeLangfuseInstanceAttributeResponse {
	s.Headers = v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponse) SetStatusCode(v int32) *DescribeLangfuseInstanceAttributeResponse {
	s.StatusCode = &v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponse) SetBody(v *DescribeLangfuseInstanceAttributeResponseBody) *DescribeLangfuseInstanceAttributeResponse {
	s.Body = v
	return s
}

func (s *DescribeLangfuseInstanceAttributeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
