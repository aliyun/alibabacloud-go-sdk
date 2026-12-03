// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iStopLatestJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *StopJobRequestBody) *StopLatestJobRequest
	GetBody() *StopJobRequestBody
}

type StopLatestJobRequest struct {
	// The parameters for stopping the instance.
	//
	// This parameter is required.
	Body *StopJobRequestBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s StopLatestJobRequest) String() string {
	return dara.Prettify(s)
}

func (s StopLatestJobRequest) GoString() string {
	return s.String()
}

func (s *StopLatestJobRequest) GetBody() *StopJobRequestBody {
	return s.Body
}

func (s *StopLatestJobRequest) SetBody(v *StopJobRequestBody) *StopLatestJobRequest {
	s.Body = v
	return s
}

func (s *StopLatestJobRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
