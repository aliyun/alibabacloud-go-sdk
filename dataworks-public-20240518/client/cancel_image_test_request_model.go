// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCancelImageTestRequest interface {
	dara.Model
	String() string
	GoString() string
	SetId(v string) *CancelImageTestRequest
	GetId() *string
	SetProcessId(v string) *CancelImageTestRequest
	GetProcessId() *string
}

type CancelImageTestRequest struct {
	// The ID of the image for which you want to cancel the test.
	//
	// - If you omit `ProcessId`, the current test of the image is canceled. You can call the [ListImages](https://api.aliyun.com/document/dataworks-public/2024-05-18/ListImages) operation to find the target image and confirm that `PagingInfo.ImageList[].PublishStage` is `Testing`.
	//
	// - If you specify `ProcessId`, the specified test execution is canceled. Use the `Data.ProcessId` value returned when you call the [RunImageTest](https://api.aliyun.com/document/dataworks-public/2024-05-18/RunImageTest) operation for the same image.
	//
	// This parameter is required.
	//
	// example:
	//
	// Custom_image_xxxx_xxxx
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the image test execution to cancel.
	//
	// example:
	//
	// 582d4896-d224-413b-b883-239eeebe0bc5
	ProcessId *string `json:"ProcessId,omitempty" xml:"ProcessId,omitempty"`
}

func (s CancelImageTestRequest) String() string {
	return dara.Prettify(s)
}

func (s CancelImageTestRequest) GoString() string {
	return s.String()
}

func (s *CancelImageTestRequest) GetId() *string {
	return s.Id
}

func (s *CancelImageTestRequest) GetProcessId() *string {
	return s.ProcessId
}

func (s *CancelImageTestRequest) SetId(v string) *CancelImageTestRequest {
	s.Id = &v
	return s
}

func (s *CancelImageTestRequest) SetProcessId(v string) *CancelImageTestRequest {
	s.ProcessId = &v
	return s
}

func (s *CancelImageTestRequest) Validate() error {
	return dara.Validate(s)
}
