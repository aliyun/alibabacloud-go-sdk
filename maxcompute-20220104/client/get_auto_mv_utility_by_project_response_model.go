// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoMvUtilityByProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAutoMvUtilityByProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAutoMvUtilityByProjectResponse
	GetStatusCode() *int32
	SetBody(v *GetAutoMvUtilityByProjectResponseBody) *GetAutoMvUtilityByProjectResponse
	GetBody() *GetAutoMvUtilityByProjectResponseBody
}

type GetAutoMvUtilityByProjectResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAutoMvUtilityByProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAutoMvUtilityByProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAutoMvUtilityByProjectResponse) GoString() string {
	return s.String()
}

func (s *GetAutoMvUtilityByProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAutoMvUtilityByProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAutoMvUtilityByProjectResponse) GetBody() *GetAutoMvUtilityByProjectResponseBody {
	return s.Body
}

func (s *GetAutoMvUtilityByProjectResponse) SetHeaders(v map[string]*string) *GetAutoMvUtilityByProjectResponse {
	s.Headers = v
	return s
}

func (s *GetAutoMvUtilityByProjectResponse) SetStatusCode(v int32) *GetAutoMvUtilityByProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAutoMvUtilityByProjectResponse) SetBody(v *GetAutoMvUtilityByProjectResponseBody) *GetAutoMvUtilityByProjectResponse {
	s.Body = v
	return s
}

func (s *GetAutoMvUtilityByProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
