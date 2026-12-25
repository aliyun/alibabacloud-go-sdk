// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMountTableToCategoryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *MountTableToCategoryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *MountTableToCategoryResponse
	GetStatusCode() *int32
	SetBody(v *MountTableToCategoryResponseBody) *MountTableToCategoryResponse
	GetBody() *MountTableToCategoryResponseBody
}

type MountTableToCategoryResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *MountTableToCategoryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s MountTableToCategoryResponse) String() string {
	return dara.Prettify(s)
}

func (s MountTableToCategoryResponse) GoString() string {
	return s.String()
}

func (s *MountTableToCategoryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *MountTableToCategoryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *MountTableToCategoryResponse) GetBody() *MountTableToCategoryResponseBody {
	return s.Body
}

func (s *MountTableToCategoryResponse) SetHeaders(v map[string]*string) *MountTableToCategoryResponse {
	s.Headers = v
	return s
}

func (s *MountTableToCategoryResponse) SetStatusCode(v int32) *MountTableToCategoryResponse {
	s.StatusCode = &v
	return s
}

func (s *MountTableToCategoryResponse) SetBody(v *MountTableToCategoryResponseBody) *MountTableToCategoryResponse {
	s.Body = v
	return s
}

func (s *MountTableToCategoryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
