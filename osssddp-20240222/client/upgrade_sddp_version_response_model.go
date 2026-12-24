// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpgradeSddpVersionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpgradeSddpVersionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpgradeSddpVersionResponse
	GetStatusCode() *int32
	SetBody(v *UpgradeSddpVersionResponseBody) *UpgradeSddpVersionResponse
	GetBody() *UpgradeSddpVersionResponseBody
}

type UpgradeSddpVersionResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpgradeSddpVersionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpgradeSddpVersionResponse) String() string {
	return dara.Prettify(s)
}

func (s UpgradeSddpVersionResponse) GoString() string {
	return s.String()
}

func (s *UpgradeSddpVersionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpgradeSddpVersionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpgradeSddpVersionResponse) GetBody() *UpgradeSddpVersionResponseBody {
	return s.Body
}

func (s *UpgradeSddpVersionResponse) SetHeaders(v map[string]*string) *UpgradeSddpVersionResponse {
	s.Headers = v
	return s
}

func (s *UpgradeSddpVersionResponse) SetStatusCode(v int32) *UpgradeSddpVersionResponse {
	s.StatusCode = &v
	return s
}

func (s *UpgradeSddpVersionResponse) SetBody(v *UpgradeSddpVersionResponseBody) *UpgradeSddpVersionResponse {
	s.Body = v
	return s
}

func (s *UpgradeSddpVersionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
