// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateLiveSnapshotTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOverwriteFormat(v string) *UpdateLiveSnapshotTemplateRequest
	GetOverwriteFormat() *string
	SetSequenceFormat(v string) *UpdateLiveSnapshotTemplateRequest
	GetSequenceFormat() *string
	SetTemplateId(v string) *UpdateLiveSnapshotTemplateRequest
	GetTemplateId() *string
	SetTemplateName(v string) *UpdateLiveSnapshotTemplateRequest
	GetTemplateName() *string
	SetTimeInterval(v int32) *UpdateLiveSnapshotTemplateRequest
	GetTimeInterval() *int32
}

type UpdateLiveSnapshotTemplateRequest struct {
	// The file format for overwrite snapshots.
	//
	// - It cannot start with a forward slash (/) and currently supports only the .jpg extension.
	//
	// - The maximum length is 255 characters.
	//
	// - Supported placeholder: {JobId}, which indicates the snapshot job ID.
	//
	// - Placeholders such as {UnixTimestamp}, {Sequence}, and {Date} are not allowed.
	//
	// - You must specify at least one of the file formats for overwrite snapshots and sequence snapshots.
	//
	// example:
	//
	// snapshot/{JobId}.jpg
	OverwriteFormat *string `json:"OverwriteFormat,omitempty" xml:"OverwriteFormat,omitempty"`
	// The file format for sequence snapshots.
	//
	// - It cannot start with a forward slash (/) and currently supports only the .jpg extension.
	//
	// - The maximum length is 255 characters.
	//
	// - Supported placeholders: {JobId} (snapshot job ID), {Date} (snapshot date), {UnixTimestamp} (timestamp), and {Sequence} (sequence number). You must specify at least one of {UnixTimestamp} and {Sequence}.
	//
	// - You must specify at least one of the file formats for overwrite snapshots and sequence snapshots.
	//
	// example:
	//
	// snapshot/{JobId}/{UnixTimestamp}.jpg
	SequenceFormat *string `json:"SequenceFormat,omitempty" xml:"SequenceFormat,omitempty"`
	// The template ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// ****a046-263c-3560-978a-fb287782****
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The template name. The maximum length is 128 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// template1
	TemplateName *string `json:"TemplateName,omitempty" xml:"TemplateName,omitempty"`
	// The time interval between snapshots, in seconds. Valid values: 5 to 3600.
	//
	// This parameter is required.
	//
	// example:
	//
	// 5
	TimeInterval *int32 `json:"TimeInterval,omitempty" xml:"TimeInterval,omitempty"`
}

func (s UpdateLiveSnapshotTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateLiveSnapshotTemplateRequest) GoString() string {
	return s.String()
}

func (s *UpdateLiveSnapshotTemplateRequest) GetOverwriteFormat() *string {
	return s.OverwriteFormat
}

func (s *UpdateLiveSnapshotTemplateRequest) GetSequenceFormat() *string {
	return s.SequenceFormat
}

func (s *UpdateLiveSnapshotTemplateRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *UpdateLiveSnapshotTemplateRequest) GetTemplateName() *string {
	return s.TemplateName
}

func (s *UpdateLiveSnapshotTemplateRequest) GetTimeInterval() *int32 {
	return s.TimeInterval
}

func (s *UpdateLiveSnapshotTemplateRequest) SetOverwriteFormat(v string) *UpdateLiveSnapshotTemplateRequest {
	s.OverwriteFormat = &v
	return s
}

func (s *UpdateLiveSnapshotTemplateRequest) SetSequenceFormat(v string) *UpdateLiveSnapshotTemplateRequest {
	s.SequenceFormat = &v
	return s
}

func (s *UpdateLiveSnapshotTemplateRequest) SetTemplateId(v string) *UpdateLiveSnapshotTemplateRequest {
	s.TemplateId = &v
	return s
}

func (s *UpdateLiveSnapshotTemplateRequest) SetTemplateName(v string) *UpdateLiveSnapshotTemplateRequest {
	s.TemplateName = &v
	return s
}

func (s *UpdateLiveSnapshotTemplateRequest) SetTimeInterval(v int32) *UpdateLiveSnapshotTemplateRequest {
	s.TimeInterval = &v
	return s
}

func (s *UpdateLiveSnapshotTemplateRequest) Validate() error {
	return dara.Validate(s)
}
