// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyInstanceMetadataResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyInstanceMetadataResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyInstanceMetadataResponse
	GetStatusCode() *int32
	SetBody(v *ModifyInstanceMetadataResponseBody) *ModifyInstanceMetadataResponse
	GetBody() *ModifyInstanceMetadataResponseBody
}

type ModifyInstanceMetadataResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyInstanceMetadataResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyInstanceMetadataResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyInstanceMetadataResponse) GoString() string {
	return s.String()
}

func (s *ModifyInstanceMetadataResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyInstanceMetadataResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyInstanceMetadataResponse) GetBody() *ModifyInstanceMetadataResponseBody {
	return s.Body
}

func (s *ModifyInstanceMetadataResponse) SetHeaders(v map[string]*string) *ModifyInstanceMetadataResponse {
	s.Headers = v
	return s
}

func (s *ModifyInstanceMetadataResponse) SetStatusCode(v int32) *ModifyInstanceMetadataResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyInstanceMetadataResponse) SetBody(v *ModifyInstanceMetadataResponseBody) *ModifyInstanceMetadataResponse {
	s.Body = v
	return s
}

func (s *ModifyInstanceMetadataResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
