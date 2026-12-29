// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDeleteVulWhitelistResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyDeleteVulWhitelistResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyDeleteVulWhitelistResponse
	GetStatusCode() *int32
	SetBody(v *ModifyDeleteVulWhitelistResponseBody) *ModifyDeleteVulWhitelistResponse
	GetBody() *ModifyDeleteVulWhitelistResponseBody
}

type ModifyDeleteVulWhitelistResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyDeleteVulWhitelistResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyDeleteVulWhitelistResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyDeleteVulWhitelistResponse) GoString() string {
	return s.String()
}

func (s *ModifyDeleteVulWhitelistResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyDeleteVulWhitelistResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyDeleteVulWhitelistResponse) GetBody() *ModifyDeleteVulWhitelistResponseBody {
	return s.Body
}

func (s *ModifyDeleteVulWhitelistResponse) SetHeaders(v map[string]*string) *ModifyDeleteVulWhitelistResponse {
	s.Headers = v
	return s
}

func (s *ModifyDeleteVulWhitelistResponse) SetStatusCode(v int32) *ModifyDeleteVulWhitelistResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyDeleteVulWhitelistResponse) SetBody(v *ModifyDeleteVulWhitelistResponseBody) *ModifyDeleteVulWhitelistResponse {
	s.Body = v
	return s
}

func (s *ModifyDeleteVulWhitelistResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
