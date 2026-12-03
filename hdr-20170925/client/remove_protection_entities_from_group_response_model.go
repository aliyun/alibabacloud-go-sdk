// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveProtectionEntitiesFromGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveProtectionEntitiesFromGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveProtectionEntitiesFromGroupResponse
	GetStatusCode() *int32
	SetBody(v *RemoveProtectionEntitiesFromGroupResponseBody) *RemoveProtectionEntitiesFromGroupResponse
	GetBody() *RemoveProtectionEntitiesFromGroupResponseBody
}

type RemoveProtectionEntitiesFromGroupResponse struct {
	Headers    map[string]*string                             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveProtectionEntitiesFromGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveProtectionEntitiesFromGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveProtectionEntitiesFromGroupResponse) GoString() string {
	return s.String()
}

func (s *RemoveProtectionEntitiesFromGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveProtectionEntitiesFromGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveProtectionEntitiesFromGroupResponse) GetBody() *RemoveProtectionEntitiesFromGroupResponseBody {
	return s.Body
}

func (s *RemoveProtectionEntitiesFromGroupResponse) SetHeaders(v map[string]*string) *RemoveProtectionEntitiesFromGroupResponse {
	s.Headers = v
	return s
}

func (s *RemoveProtectionEntitiesFromGroupResponse) SetStatusCode(v int32) *RemoveProtectionEntitiesFromGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveProtectionEntitiesFromGroupResponse) SetBody(v *RemoveProtectionEntitiesFromGroupResponseBody) *RemoveProtectionEntitiesFromGroupResponse {
	s.Body = v
	return s
}

func (s *RemoveProtectionEntitiesFromGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
