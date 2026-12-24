// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSyncNotifyTargetFromV1ManuallyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SyncNotifyTargetFromV1ManuallyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SyncNotifyTargetFromV1ManuallyResponse
	GetStatusCode() *int32
	SetBody(v *SyncNotifyTargetFromV1ManuallyResponseBody) *SyncNotifyTargetFromV1ManuallyResponse
	GetBody() *SyncNotifyTargetFromV1ManuallyResponseBody
}

type SyncNotifyTargetFromV1ManuallyResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SyncNotifyTargetFromV1ManuallyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SyncNotifyTargetFromV1ManuallyResponse) String() string {
	return dara.Prettify(s)
}

func (s SyncNotifyTargetFromV1ManuallyResponse) GoString() string {
	return s.String()
}

func (s *SyncNotifyTargetFromV1ManuallyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SyncNotifyTargetFromV1ManuallyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SyncNotifyTargetFromV1ManuallyResponse) GetBody() *SyncNotifyTargetFromV1ManuallyResponseBody {
	return s.Body
}

func (s *SyncNotifyTargetFromV1ManuallyResponse) SetHeaders(v map[string]*string) *SyncNotifyTargetFromV1ManuallyResponse {
	s.Headers = v
	return s
}

func (s *SyncNotifyTargetFromV1ManuallyResponse) SetStatusCode(v int32) *SyncNotifyTargetFromV1ManuallyResponse {
	s.StatusCode = &v
	return s
}

func (s *SyncNotifyTargetFromV1ManuallyResponse) SetBody(v *SyncNotifyTargetFromV1ManuallyResponseBody) *SyncNotifyTargetFromV1ManuallyResponse {
	s.Body = v
	return s
}

func (s *SyncNotifyTargetFromV1ManuallyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
