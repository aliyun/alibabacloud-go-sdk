// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpSyncAssetsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpSyncAssetsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpSyncAssetsResponse
	GetStatusCode() *int32
	SetBody(v *SddpSyncAssetsResponseBody) *SddpSyncAssetsResponse
	GetBody() *SddpSyncAssetsResponseBody
}

type SddpSyncAssetsResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpSyncAssetsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpSyncAssetsResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpSyncAssetsResponse) GoString() string {
	return s.String()
}

func (s *SddpSyncAssetsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpSyncAssetsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpSyncAssetsResponse) GetBody() *SddpSyncAssetsResponseBody {
	return s.Body
}

func (s *SddpSyncAssetsResponse) SetHeaders(v map[string]*string) *SddpSyncAssetsResponse {
	s.Headers = v
	return s
}

func (s *SddpSyncAssetsResponse) SetStatusCode(v int32) *SddpSyncAssetsResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpSyncAssetsResponse) SetBody(v *SddpSyncAssetsResponseBody) *SddpSyncAssetsResponse {
	s.Body = v
	return s
}

func (s *SddpSyncAssetsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
