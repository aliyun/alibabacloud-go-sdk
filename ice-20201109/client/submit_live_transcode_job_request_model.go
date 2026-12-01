// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitLiveTranscodeJobRequest interface {
	dara.Model
	String() string
	GoString() string
	SetName(v string) *SubmitLiveTranscodeJobRequest
	GetName() *string
	SetStartMode(v int32) *SubmitLiveTranscodeJobRequest
	GetStartMode() *int32
	SetStreamInput(v *SubmitLiveTranscodeJobRequestStreamInput) *SubmitLiveTranscodeJobRequest
	GetStreamInput() *SubmitLiveTranscodeJobRequestStreamInput
	SetTemplateId(v string) *SubmitLiveTranscodeJobRequest
	GetTemplateId() *string
	SetTimedConfig(v *SubmitLiveTranscodeJobRequestTimedConfig) *SubmitLiveTranscodeJobRequest
	GetTimedConfig() *SubmitLiveTranscodeJobRequestTimedConfig
	SetTranscodeOutput(v *SubmitLiveTranscodeJobRequestTranscodeOutput) *SubmitLiveTranscodeJobRequest
	GetTranscodeOutput() *SubmitLiveTranscodeJobRequestTranscodeOutput
}

type SubmitLiveTranscodeJobRequest struct {
	// The name of the task.
	//
	// This parameter is required.
	//
	// example:
	//
	// task1
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The start mode. Valid values:
	//
	// - 0: Starts the task immediately.
	//
	// - 1: Starts the task at a scheduled time.
	//
	// This parameter is required.
	//
	// example:
	//
	// 0
	StartMode *int32 `json:"StartMode,omitempty" xml:"StartMode,omitempty"`
	// The stream input information.
	//
	// This parameter is required.
	StreamInput *SubmitLiveTranscodeJobRequestStreamInput `json:"StreamInput,omitempty" xml:"StreamInput,omitempty" type:"Struct"`
	// The ID of the template.
	//
	// This parameter is required.
	//
	// example:
	//
	// ****96e8864746a0b6f3****
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
	// The configuration of the scheduled task.
	//
	// This parameter is required when StartMode is set to 1.
	TimedConfig *SubmitLiveTranscodeJobRequestTimedConfig `json:"TimedConfig,omitempty" xml:"TimedConfig,omitempty" type:"Struct"`
	// The transcoding output information.
	//
	// This parameter is required.
	TranscodeOutput *SubmitLiveTranscodeJobRequestTranscodeOutput `json:"TranscodeOutput,omitempty" xml:"TranscodeOutput,omitempty" type:"Struct"`
}

func (s SubmitLiveTranscodeJobRequest) String() string {
	return dara.Prettify(s)
}

func (s SubmitLiveTranscodeJobRequest) GoString() string {
	return s.String()
}

func (s *SubmitLiveTranscodeJobRequest) GetName() *string {
	return s.Name
}

func (s *SubmitLiveTranscodeJobRequest) GetStartMode() *int32 {
	return s.StartMode
}

func (s *SubmitLiveTranscodeJobRequest) GetStreamInput() *SubmitLiveTranscodeJobRequestStreamInput {
	return s.StreamInput
}

func (s *SubmitLiveTranscodeJobRequest) GetTemplateId() *string {
	return s.TemplateId
}

func (s *SubmitLiveTranscodeJobRequest) GetTimedConfig() *SubmitLiveTranscodeJobRequestTimedConfig {
	return s.TimedConfig
}

func (s *SubmitLiveTranscodeJobRequest) GetTranscodeOutput() *SubmitLiveTranscodeJobRequestTranscodeOutput {
	return s.TranscodeOutput
}

func (s *SubmitLiveTranscodeJobRequest) SetName(v string) *SubmitLiveTranscodeJobRequest {
	s.Name = &v
	return s
}

func (s *SubmitLiveTranscodeJobRequest) SetStartMode(v int32) *SubmitLiveTranscodeJobRequest {
	s.StartMode = &v
	return s
}

func (s *SubmitLiveTranscodeJobRequest) SetStreamInput(v *SubmitLiveTranscodeJobRequestStreamInput) *SubmitLiveTranscodeJobRequest {
	s.StreamInput = v
	return s
}

func (s *SubmitLiveTranscodeJobRequest) SetTemplateId(v string) *SubmitLiveTranscodeJobRequest {
	s.TemplateId = &v
	return s
}

func (s *SubmitLiveTranscodeJobRequest) SetTimedConfig(v *SubmitLiveTranscodeJobRequestTimedConfig) *SubmitLiveTranscodeJobRequest {
	s.TimedConfig = v
	return s
}

func (s *SubmitLiveTranscodeJobRequest) SetTranscodeOutput(v *SubmitLiveTranscodeJobRequestTranscodeOutput) *SubmitLiveTranscodeJobRequest {
	s.TranscodeOutput = v
	return s
}

func (s *SubmitLiveTranscodeJobRequest) Validate() error {
	if s.StreamInput != nil {
		if err := s.StreamInput.Validate(); err != nil {
			return err
		}
	}
	if s.TimedConfig != nil {
		if err := s.TimedConfig.Validate(); err != nil {
			return err
		}
	}
	if s.TranscodeOutput != nil {
		if err := s.TranscodeOutput.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SubmitLiveTranscodeJobRequestStreamInput struct {
	// The URL of the input stream.
	//
	// This parameter is required.
	//
	// example:
	//
	// rtmp://mydomain/app/stream1
	InputUrl *string `json:"InputUrl,omitempty" xml:"InputUrl,omitempty"`
	// The type of the input stream. Only RTMP is supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// rtmp
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s SubmitLiveTranscodeJobRequestStreamInput) String() string {
	return dara.Prettify(s)
}

func (s SubmitLiveTranscodeJobRequestStreamInput) GoString() string {
	return s.String()
}

func (s *SubmitLiveTranscodeJobRequestStreamInput) GetInputUrl() *string {
	return s.InputUrl
}

func (s *SubmitLiveTranscodeJobRequestStreamInput) GetType() *string {
	return s.Type
}

func (s *SubmitLiveTranscodeJobRequestStreamInput) SetInputUrl(v string) *SubmitLiveTranscodeJobRequestStreamInput {
	s.InputUrl = &v
	return s
}

func (s *SubmitLiveTranscodeJobRequestStreamInput) SetType(v string) *SubmitLiveTranscodeJobRequestStreamInput {
	s.Type = &v
	return s
}

func (s *SubmitLiveTranscodeJobRequestStreamInput) Validate() error {
	return dara.Validate(s)
}

type SubmitLiveTranscodeJobRequestTimedConfig struct {
	// The stop time of the transcoding task.
	//
	// 	Notice: The interval between the stop time and the current time cannot exceed 7 days.</notice>. The time is in ISO 8601 format and must be in UTC (ending with Z).
	//
	// example:
	//
	// 2022-07-20T08:20:32Z
	EndTime *string `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
	// The start time of the transcoding task.
	//
	// 	Notice: The interval between the start time and the current time cannot exceed 7 days.</notice>. The time is in ISO 8601 format and must be in UTC (ending with Z).
	//
	// example:
	//
	// 2022-02-21T00:00:00Z
	StartTime *string `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
}

func (s SubmitLiveTranscodeJobRequestTimedConfig) String() string {
	return dara.Prettify(s)
}

func (s SubmitLiveTranscodeJobRequestTimedConfig) GoString() string {
	return s.String()
}

func (s *SubmitLiveTranscodeJobRequestTimedConfig) GetEndTime() *string {
	return s.EndTime
}

func (s *SubmitLiveTranscodeJobRequestTimedConfig) GetStartTime() *string {
	return s.StartTime
}

func (s *SubmitLiveTranscodeJobRequestTimedConfig) SetEndTime(v string) *SubmitLiveTranscodeJobRequestTimedConfig {
	s.EndTime = &v
	return s
}

func (s *SubmitLiveTranscodeJobRequestTimedConfig) SetStartTime(v string) *SubmitLiveTranscodeJobRequestTimedConfig {
	s.StartTime = &v
	return s
}

func (s *SubmitLiveTranscodeJobRequestTimedConfig) Validate() error {
	return dara.Validate(s)
}

type SubmitLiveTranscodeJobRequestTranscodeOutput struct {
	// The streaming domain name for ApsaraVideo Live.
	//
	// example:
	//
	// mydomain
	DomainName *string `json:"DomainName,omitempty" xml:"DomainName,omitempty"`
	// The type of the output stream.
	//
	// LiveCenter: the URL generated based on the ApsaraVideo Live domain name.
	//
	// > Currently, only LiveCenter is supported.
	//
	// This parameter is required.
	//
	// example:
	//
	// LiveCenter
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s SubmitLiveTranscodeJobRequestTranscodeOutput) String() string {
	return dara.Prettify(s)
}

func (s SubmitLiveTranscodeJobRequestTranscodeOutput) GoString() string {
	return s.String()
}

func (s *SubmitLiveTranscodeJobRequestTranscodeOutput) GetDomainName() *string {
	return s.DomainName
}

func (s *SubmitLiveTranscodeJobRequestTranscodeOutput) GetType() *string {
	return s.Type
}

func (s *SubmitLiveTranscodeJobRequestTranscodeOutput) SetDomainName(v string) *SubmitLiveTranscodeJobRequestTranscodeOutput {
	s.DomainName = &v
	return s
}

func (s *SubmitLiveTranscodeJobRequestTranscodeOutput) SetType(v string) *SubmitLiveTranscodeJobRequestTranscodeOutput {
	s.Type = &v
	return s
}

func (s *SubmitLiveTranscodeJobRequestTranscodeOutput) Validate() error {
	return dara.Validate(s)
}
