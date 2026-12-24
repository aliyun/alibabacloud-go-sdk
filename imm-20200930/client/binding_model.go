// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBinding interface {
	dara.Model
	String() string
	GoString() string
	SetCreateTime(v string) *Binding
	GetCreateTime() *string
	SetDatasetName(v string) *Binding
	GetDatasetName() *string
	SetPhase(v string) *Binding
	GetPhase() *string
	SetProjectName(v string) *Binding
	GetProjectName() *string
	SetReason(v string) *Binding
	GetReason() *string
	SetState(v string) *Binding
	GetState() *string
	SetURI(v string) *Binding
	GetURI() *string
	SetUpdateTime(v string) *Binding
	GetUpdateTime() *string
}

type Binding struct {
	// The timestamp when the association between the dataset and the OSS bucket was created, in RFC3339Nano format.
	//
	// example:
	//
	// 2021-06-29T14:50:13.011643661+08:00
	CreateTime *string `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The name of the dataset.
	//
	// example:
	//
	// dataset001
	DatasetName *string `json:"DatasetName,omitempty" xml:"DatasetName,omitempty"`
	// The scan type. Valid values:
	//
	// - FullScanning: A full scan is in progress.
	//
	// - IncrementalScanning: An incremental scan is in progress.
	//
	// example:
	//
	// FullScanning
	Phase *string `json:"Phase,omitempty" xml:"Phase,omitempty"`
	// The name of the project.
	//
	// example:
	//
	// immtest
	ProjectName *string `json:"ProjectName,omitempty" xml:"ProjectName,omitempty"`
	// Reason
	//
	// example:
	//
	// Suspended
	Reason *string `json:"Reason,omitempty" xml:"Reason,omitempty"`
	// The state of the association between the dataset and the OSS bucket. Valid values:
	//
	// - Ready: The association is being prepared after creation.
	//
	// - Stopped: The association is suspended.
	//
	// - Running: The association is running.
	//
	// - Retrying: The association creation is being retried.
	//
	// - Failed: The association failed to be created.
	//
	// - Deleted: The association is deleted.
	//
	// example:
	//
	// Running
	State *string `json:"State,omitempty" xml:"State,omitempty"`
	// The URI of the Object Storage Service (OSS) bucket associated with the dataset.
	//
	// The OSS bucket URI is in the `oss://${bucketname}` format, where `bucketname` is the name of the OSS bucket that resides in the same region as the current project.
	//
	// example:
	//
	// oss://examplebucket
	URI *string `json:"URI,omitempty" xml:"URI,omitempty"`
	// The timestamp when the association between the dataset and the OSS bucket was updated, in RFC3339Nano format.
	//
	// >After an association is created, if it has not been suspended or restarted, the update timestamp is the same as the creation timestamp.
	//
	// example:
	//
	// 2021-06-29T14:50:13.011643661+08:00
	UpdateTime *string `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
}

func (s Binding) String() string {
	return dara.Prettify(s)
}

func (s Binding) GoString() string {
	return s.String()
}

func (s *Binding) GetCreateTime() *string {
	return s.CreateTime
}

func (s *Binding) GetDatasetName() *string {
	return s.DatasetName
}

func (s *Binding) GetPhase() *string {
	return s.Phase
}

func (s *Binding) GetProjectName() *string {
	return s.ProjectName
}

func (s *Binding) GetReason() *string {
	return s.Reason
}

func (s *Binding) GetState() *string {
	return s.State
}

func (s *Binding) GetURI() *string {
	return s.URI
}

func (s *Binding) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *Binding) SetCreateTime(v string) *Binding {
	s.CreateTime = &v
	return s
}

func (s *Binding) SetDatasetName(v string) *Binding {
	s.DatasetName = &v
	return s
}

func (s *Binding) SetPhase(v string) *Binding {
	s.Phase = &v
	return s
}

func (s *Binding) SetProjectName(v string) *Binding {
	s.ProjectName = &v
	return s
}

func (s *Binding) SetReason(v string) *Binding {
	s.Reason = &v
	return s
}

func (s *Binding) SetState(v string) *Binding {
	s.State = &v
	return s
}

func (s *Binding) SetURI(v string) *Binding {
	s.URI = &v
	return s
}

func (s *Binding) SetUpdateTime(v string) *Binding {
	s.UpdateTime = &v
	return s
}

func (s *Binding) Validate() error {
	return dara.Validate(s)
}
