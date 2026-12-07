// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAutoUpgradeInOneGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AutoUpgradeInOneGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AutoUpgradeInOneGroupResponse
	GetStatusCode() *int32
	SetBody(v *AutoUpgradeInOneGroupResponseBody) *AutoUpgradeInOneGroupResponse
	GetBody() *AutoUpgradeInOneGroupResponseBody
}

type AutoUpgradeInOneGroupResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AutoUpgradeInOneGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AutoUpgradeInOneGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s AutoUpgradeInOneGroupResponse) GoString() string {
	return s.String()
}

func (s *AutoUpgradeInOneGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AutoUpgradeInOneGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AutoUpgradeInOneGroupResponse) GetBody() *AutoUpgradeInOneGroupResponseBody {
	return s.Body
}

func (s *AutoUpgradeInOneGroupResponse) SetHeaders(v map[string]*string) *AutoUpgradeInOneGroupResponse {
	s.Headers = v
	return s
}

func (s *AutoUpgradeInOneGroupResponse) SetStatusCode(v int32) *AutoUpgradeInOneGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *AutoUpgradeInOneGroupResponse) SetBody(v *AutoUpgradeInOneGroupResponseBody) *AutoUpgradeInOneGroupResponse {
	s.Body = v
	return s
}

func (s *AutoUpgradeInOneGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
