// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDiskPoolAttributeResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyDiskPoolAttributeResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyDiskPoolAttributeResponse
	GetStatusCode() *int32
	SetBody(v *ModifyDiskPoolAttributeResponseBody) *ModifyDiskPoolAttributeResponse
	GetBody() *ModifyDiskPoolAttributeResponseBody
}

type ModifyDiskPoolAttributeResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyDiskPoolAttributeResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyDiskPoolAttributeResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyDiskPoolAttributeResponse) GoString() string {
	return s.String()
}

func (s *ModifyDiskPoolAttributeResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyDiskPoolAttributeResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyDiskPoolAttributeResponse) GetBody() *ModifyDiskPoolAttributeResponseBody {
	return s.Body
}

func (s *ModifyDiskPoolAttributeResponse) SetHeaders(v map[string]*string) *ModifyDiskPoolAttributeResponse {
	s.Headers = v
	return s
}

func (s *ModifyDiskPoolAttributeResponse) SetStatusCode(v int32) *ModifyDiskPoolAttributeResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyDiskPoolAttributeResponse) SetBody(v *ModifyDiskPoolAttributeResponseBody) *ModifyDiskPoolAttributeResponse {
	s.Body = v
	return s
}

func (s *ModifyDiskPoolAttributeResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
