// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyAttackSurfacePaidSwitchResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyAttackSurfacePaidSwitchResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyAttackSurfacePaidSwitchResponse
	GetStatusCode() *int32
	SetBody(v *ModifyAttackSurfacePaidSwitchResponseBody) *ModifyAttackSurfacePaidSwitchResponse
	GetBody() *ModifyAttackSurfacePaidSwitchResponseBody
}

type ModifyAttackSurfacePaidSwitchResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyAttackSurfacePaidSwitchResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyAttackSurfacePaidSwitchResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyAttackSurfacePaidSwitchResponse) GoString() string {
	return s.String()
}

func (s *ModifyAttackSurfacePaidSwitchResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyAttackSurfacePaidSwitchResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyAttackSurfacePaidSwitchResponse) GetBody() *ModifyAttackSurfacePaidSwitchResponseBody {
	return s.Body
}

func (s *ModifyAttackSurfacePaidSwitchResponse) SetHeaders(v map[string]*string) *ModifyAttackSurfacePaidSwitchResponse {
	s.Headers = v
	return s
}

func (s *ModifyAttackSurfacePaidSwitchResponse) SetStatusCode(v int32) *ModifyAttackSurfacePaidSwitchResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyAttackSurfacePaidSwitchResponse) SetBody(v *ModifyAttackSurfacePaidSwitchResponseBody) *ModifyAttackSurfacePaidSwitchResponse {
	s.Body = v
	return s
}

func (s *ModifyAttackSurfacePaidSwitchResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
