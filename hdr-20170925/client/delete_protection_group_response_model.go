// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteProtectionGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteProtectionGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteProtectionGroupResponse
	GetStatusCode() *int32
	SetBody(v *DeleteProtectionGroupResponseBody) *DeleteProtectionGroupResponse
	GetBody() *DeleteProtectionGroupResponseBody
}

type DeleteProtectionGroupResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteProtectionGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteProtectionGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteProtectionGroupResponse) GoString() string {
	return s.String()
}

func (s *DeleteProtectionGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteProtectionGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteProtectionGroupResponse) GetBody() *DeleteProtectionGroupResponseBody {
	return s.Body
}

func (s *DeleteProtectionGroupResponse) SetHeaders(v map[string]*string) *DeleteProtectionGroupResponse {
	s.Headers = v
	return s
}

func (s *DeleteProtectionGroupResponse) SetStatusCode(v int32) *DeleteProtectionGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteProtectionGroupResponse) SetBody(v *DeleteProtectionGroupResponseBody) *DeleteProtectionGroupResponse {
	s.Body = v
	return s
}

func (s *DeleteProtectionGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
