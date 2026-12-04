// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAutoClusterUtilityByProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAutoClusterUtilityByProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAutoClusterUtilityByProjectResponse
	GetStatusCode() *int32
	SetBody(v *GetAutoClusterUtilityByProjectResponseBody) *GetAutoClusterUtilityByProjectResponse
	GetBody() *GetAutoClusterUtilityByProjectResponseBody
}

type GetAutoClusterUtilityByProjectResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAutoClusterUtilityByProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAutoClusterUtilityByProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAutoClusterUtilityByProjectResponse) GoString() string {
	return s.String()
}

func (s *GetAutoClusterUtilityByProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAutoClusterUtilityByProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAutoClusterUtilityByProjectResponse) GetBody() *GetAutoClusterUtilityByProjectResponseBody {
	return s.Body
}

func (s *GetAutoClusterUtilityByProjectResponse) SetHeaders(v map[string]*string) *GetAutoClusterUtilityByProjectResponse {
	s.Headers = v
	return s
}

func (s *GetAutoClusterUtilityByProjectResponse) SetStatusCode(v int32) *GetAutoClusterUtilityByProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAutoClusterUtilityByProjectResponse) SetBody(v *GetAutoClusterUtilityByProjectResponseBody) *GetAutoClusterUtilityByProjectResponse {
	s.Body = v
	return s
}

func (s *GetAutoClusterUtilityByProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
