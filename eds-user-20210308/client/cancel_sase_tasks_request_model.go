// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelSaseTasksRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *CancelSaseTasksRequest
	GetBusinessChannel() *string
	SetTaskIds(v []*string) *CancelSaseTasksRequest
	GetTaskIds() []*string
}

type CancelSaseTasksRequest struct {
	// The business channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The IDs of the SASE tasks to cancel.
	TaskIds []*string `json:"TaskIds,omitempty" xml:"TaskIds,omitempty" type:"Repeated"`
}

func (s CancelSaseTasksRequest) String() string {
	return dara.Prettify(s)
}

func (s CancelSaseTasksRequest) GoString() string {
	return s.String()
}

func (s *CancelSaseTasksRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *CancelSaseTasksRequest) GetTaskIds() []*string {
	return s.TaskIds
}

func (s *CancelSaseTasksRequest) SetBusinessChannel(v string) *CancelSaseTasksRequest {
	s.BusinessChannel = &v
	return s
}

func (s *CancelSaseTasksRequest) SetTaskIds(v []*string) *CancelSaseTasksRequest {
	s.TaskIds = v
	return s
}

func (s *CancelSaseTasksRequest) Validate() error {
	return dara.Validate(s)
}
