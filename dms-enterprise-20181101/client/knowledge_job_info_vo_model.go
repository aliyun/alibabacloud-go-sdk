// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iKnowledgeJobInfoVO interface {
	dara.Model
	String() string
	GoString() string
	SetCreateTime(v string) *KnowledgeJobInfoVO
	GetCreateTime() *string
	SetCreator(v string) *KnowledgeJobInfoVO
	GetCreator() *string
	SetDescription(v string) *KnowledgeJobInfoVO
	GetDescription() *string
	SetEndTime(v string) *KnowledgeJobInfoVO
	GetEndTime() *string
	SetJobId(v int32) *KnowledgeJobInfoVO
	GetJobId() *int32
	SetKnowledgeCnt(v int32) *KnowledgeJobInfoVO
	GetKnowledgeCnt() *int32
	SetProgress(v int32) *KnowledgeJobInfoVO
	GetProgress() *int32
	SetShowJobId(v string) *KnowledgeJobInfoVO
	GetShowJobId() *string
	SetStatus(v string) *KnowledgeJobInfoVO
	GetStatus() *string
	SetSupplement(v string) *KnowledgeJobInfoVO
	GetSupplement() *string
	SetTableCnt(v int32) *KnowledgeJobInfoVO
	GetTableCnt() *int32
}

type KnowledgeJobInfoVO struct {
	// The creation time of the task. The format is yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-10-22 10:00:00
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The creator of the task.
	//
	// example:
	//
	// Sample user
	Creator *string `json:"Creator,omitempty" xml:"Creator,omitempty"`
	// The description of the task provided when the task is created.
	//
	// example:
	//
	// Inventory the business knowledge of the order database
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The end time of the task. The format is yyyy-MM-dd HH:mm:ss.
	//
	// example:
	//
	// 2026-10-22 10:30:00
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The ID of the knowledge inventory task.
	//
	// example:
	//
	// 1
	JobId *int32 `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The number of knowledge items inventoried in the task, which is the sum of the counts of all knowledge types.
	//
	// example:
	//
	// 25
	KnowledgeCnt *int32 `json:"KnowledgeCnt,omitempty" xml:"KnowledgeCnt,omitempty"`
	// The execution progress of the task, in percentage. It is calculated as the average progress of all subtasks. If there are no subtasks, the value is 0.
	//
	// example:
	//
	// 100
	Progress *int32 `json:"Progress,omitempty" xml:"Progress,omitempty"`
	// The task number for display. If the task ID is less than 1000, it is padded to four digits. For example, if the task ID is 1, TASK_0001 is displayed.
	//
	// example:
	//
	// TASK_0001
	ShowJobId *string `json:"ShowJobId,omitempty" xml:"ShowJobId,omitempty"`
	// The status of the knowledge inventory task. Valid values:
	//
	// - INIT: The task is created.
	//
	// - RUNNING: The task is running.
	//
	// - INTERCEPT: The task is interrupted.
	//
	// - FAILED: The task failed.
	//
	// - OVER: The task is terminated.
	//
	// - SUCCESS: The task succeeded.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The supplementary information provided when the task is created.
	//
	// example:
	//
	// Focus on sorting out the relationship between order and payment data
	Supplement *string `json:"Supplement,omitempty" xml:"Supplement,omitempty"`
	// The number of tables involved in the task.
	//
	// example:
	//
	// 10
	TableCnt *int32 `json:"TableCnt,omitempty" xml:"TableCnt,omitempty"`
}

func (s KnowledgeJobInfoVO) String() string {
	return dara.Prettify(s)
}

func (s KnowledgeJobInfoVO) GoString() string {
	return s.String()
}

func (s *KnowledgeJobInfoVO) GetCreateTime() *string {
	return s.CreateTime
}

func (s *KnowledgeJobInfoVO) GetCreator() *string {
	return s.Creator
}

func (s *KnowledgeJobInfoVO) GetDescription() *string {
	return s.Description
}

func (s *KnowledgeJobInfoVO) GetEndTime() *string {
	return s.EndTime
}

func (s *KnowledgeJobInfoVO) GetJobId() *int32 {
	return s.JobId
}

func (s *KnowledgeJobInfoVO) GetKnowledgeCnt() *int32 {
	return s.KnowledgeCnt
}

func (s *KnowledgeJobInfoVO) GetProgress() *int32 {
	return s.Progress
}

func (s *KnowledgeJobInfoVO) GetShowJobId() *string {
	return s.ShowJobId
}

func (s *KnowledgeJobInfoVO) GetStatus() *string {
	return s.Status
}

func (s *KnowledgeJobInfoVO) GetSupplement() *string {
	return s.Supplement
}

func (s *KnowledgeJobInfoVO) GetTableCnt() *int32 {
	return s.TableCnt
}

func (s *KnowledgeJobInfoVO) SetCreateTime(v string) *KnowledgeJobInfoVO {
	s.CreateTime = &v
	return s
}

func (s *KnowledgeJobInfoVO) SetCreator(v string) *KnowledgeJobInfoVO {
	s.Creator = &v
	return s
}

func (s *KnowledgeJobInfoVO) SetDescription(v string) *KnowledgeJobInfoVO {
	s.Description = &v
	return s
}

func (s *KnowledgeJobInfoVO) SetEndTime(v string) *KnowledgeJobInfoVO {
	s.EndTime = &v
	return s
}

func (s *KnowledgeJobInfoVO) SetJobId(v int32) *KnowledgeJobInfoVO {
	s.JobId = &v
	return s
}

func (s *KnowledgeJobInfoVO) SetKnowledgeCnt(v int32) *KnowledgeJobInfoVO {
	s.KnowledgeCnt = &v
	return s
}

func (s *KnowledgeJobInfoVO) SetProgress(v int32) *KnowledgeJobInfoVO {
	s.Progress = &v
	return s
}

func (s *KnowledgeJobInfoVO) SetShowJobId(v string) *KnowledgeJobInfoVO {
	s.ShowJobId = &v
	return s
}

func (s *KnowledgeJobInfoVO) SetStatus(v string) *KnowledgeJobInfoVO {
	s.Status = &v
	return s
}

func (s *KnowledgeJobInfoVO) SetSupplement(v string) *KnowledgeJobInfoVO {
	s.Supplement = &v
	return s
}

func (s *KnowledgeJobInfoVO) SetTableCnt(v int32) *KnowledgeJobInfoVO {
	s.TableCnt = &v
	return s
}

func (s *KnowledgeJobInfoVO) Validate() error {
	return dara.Validate(s)
}
