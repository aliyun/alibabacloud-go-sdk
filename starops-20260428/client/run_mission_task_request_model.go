// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRunMissionTaskRequest interface {
	dara.Model
	String() string
	GoString() string
}

type RunMissionTaskRequest struct {
}

func (s RunMissionTaskRequest) String() string {
	return dara.Prettify(s)
}

func (s RunMissionTaskRequest) GoString() string {
	return s.String()
}

func (s *RunMissionTaskRequest) Validate() error {
	return dara.Validate(s)
}
