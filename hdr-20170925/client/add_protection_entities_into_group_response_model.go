// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddProtectionEntitiesIntoGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddProtectionEntitiesIntoGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddProtectionEntitiesIntoGroupResponse
	GetStatusCode() *int32
	SetBody(v *AddProtectionEntitiesIntoGroupResponseBody) *AddProtectionEntitiesIntoGroupResponse
	GetBody() *AddProtectionEntitiesIntoGroupResponseBody
}

type AddProtectionEntitiesIntoGroupResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddProtectionEntitiesIntoGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddProtectionEntitiesIntoGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s AddProtectionEntitiesIntoGroupResponse) GoString() string {
	return s.String()
}

func (s *AddProtectionEntitiesIntoGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddProtectionEntitiesIntoGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddProtectionEntitiesIntoGroupResponse) GetBody() *AddProtectionEntitiesIntoGroupResponseBody {
	return s.Body
}

func (s *AddProtectionEntitiesIntoGroupResponse) SetHeaders(v map[string]*string) *AddProtectionEntitiesIntoGroupResponse {
	s.Headers = v
	return s
}

func (s *AddProtectionEntitiesIntoGroupResponse) SetStatusCode(v int32) *AddProtectionEntitiesIntoGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *AddProtectionEntitiesIntoGroupResponse) SetBody(v *AddProtectionEntitiesIntoGroupResponseBody) *AddProtectionEntitiesIntoGroupResponse {
	s.Body = v
	return s
}

func (s *AddProtectionEntitiesIntoGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
