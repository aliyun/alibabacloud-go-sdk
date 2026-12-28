// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRLTrainingProgressResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetBuffer(v *RLProgressBuffer) *GetRLTrainingProgressResponseBody
	GetBuffer() *RLProgressBuffer
	SetConfig(v *RLProgressConfig) *GetRLTrainingProgressResponseBody
	GetConfig() *RLProgressConfig
	SetEval(v *RLProgressEval) *GetRLTrainingProgressResponseBody
	GetEval() *RLProgressEval
	SetFatal(v []*RLProgressFatal) *GetRLTrainingProgressResponseBody
	GetFatal() []*RLProgressFatal
	SetFound(v bool) *GetRLTrainingProgressResponseBody
	GetFound() *bool
	SetHealthOk(v bool) *GetRLTrainingProgressResponseBody
	GetHealthOk() *bool
	SetJobId(v string) *GetRLTrainingProgressResponseBody
	GetJobId() *string
	SetLastLogTime(v int64) *GetRLTrainingProgressResponseBody
	GetLastLogTime() *int64
	SetPhase(v string) *GetRLTrainingProgressResponseBody
	GetPhase() *string
	SetPhaseTime(v int64) *GetRLTrainingProgressResponseBody
	GetPhaseTime() *int64
	SetRequestId(v string) *GetRLTrainingProgressResponseBody
	GetRequestId() *string
	SetRollout(v *RLProgressRollout) *GetRLTrainingProgressResponseBody
	GetRollout() *RLProgressRollout
	SetServerNow(v int64) *GetRLTrainingProgressResponseBody
	GetServerNow() *int64
	SetSlow(v *RLProgressSlow) *GetRLTrainingProgressResponseBody
	GetSlow() *RLProgressSlow
	SetStages(v *RLProgressStages) *GetRLTrainingProgressResponseBody
	GetStages() *RLProgressStages
	SetStep(v *RLProgressStep) *GetRLTrainingProgressResponseBody
	GetStep() *RLProgressStep
	SetThroughput(v float64) *GetRLTrainingProgressResponseBody
	GetThroughput() *float64
	SetTrainMode(v string) *GetRLTrainingProgressResponseBody
	GetTrainMode() *string
	SetTrainer(v *RLProgressTrainer) *GetRLTrainingProgressResponseBody
	GetTrainer() *RLProgressTrainer
}

type GetRLTrainingProgressResponseBody struct {
	// The readiness of the data buffer. The ETA is estimated by using the rollout completion rate as a proxy.
	//
	// if can be null:
	// true
	Buffer *RLProgressBuffer `json:"Buffer,omitempty" xml:"Buffer,omitempty"`
	// The parsing result of the training configuration dump. Unparsed fields are empty.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// {}
	Config *RLProgressConfig `json:"Config,omitempty" xml:"Config,omitempty"`
	// The readiness of the eval buffer (tag=-1).
	//
	// if can be null:
	// true
	Eval *RLProgressEval `json:"Eval,omitempty" xml:"Eval,omitempty"`
	// The fatal errors. A maximum of 5 errors are returned, and sandbox business noise is excluded.
	Fatal []*RLProgressFatal `json:"Fatal,omitempty" xml:"Fatal,omitempty" type:"Repeated"`
	// Indicates whether master-0 has logs within the query window. If the value is false, other fields use default values.
	//
	// example:
	//
	// true
	Found *bool `json:"Found,omitempty" xml:"Found,omitempty"`
	// Indicates whether no fatal errors are found. The value is true if the Fatal field is empty.
	//
	// example:
	//
	// true
	HealthOk *bool `json:"HealthOk,omitempty" xml:"HealthOk,omitempty"`
	// The job ID.
	//
	// example:
	//
	// dlc-20210126170216-xxxxxxx
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The time of the last log in UNIX seconds.
	//
	// example:
	//
	// 1787474487
	LastLogTime *int64 `json:"LastLogTime,omitempty" xml:"LastLogTime,omitempty"`
	// The original text of the latest trainer phase marker.
	//
	// example:
	//
	// disagg: actor generate sequences
	Phase *string `json:"Phase,omitempty" xml:"Phase,omitempty"`
	// The time of the phase marker in UNIX seconds, used by the frontend to calculate the dwell time.
	//
	// example:
	//
	// 1787474487
	PhaseTime *int64 `json:"PhaseTime,omitempty" xml:"PhaseTime,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The rollout throughput.
	//
	// if can be null:
	// true
	Rollout *RLProgressRollout `json:"Rollout,omitempty" xml:"Rollout,omitempty"`
	// The current server time in UNIX seconds, used by the frontend to calculate the time elapsed since the last log.
	//
	// example:
	//
	// 1787475398
	ServerNow *int64 `json:"ServerNow,omitempty" xml:"ServerNow,omitempty"`
	// The soft alerts for slow inference. A maximum of 20 details are returned.
	//
	// if can be null:
	// true
	Slow *RLProgressSlow `json:"Slow,omitempty" xml:"Slow,omitempty"`
	// The phase pipeline.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// [{\"Index\": \"Group0-Stage0\", \"StageInfo\": {\"Status\": \"FAIL\", \"EndTime\": 0, \"Jobs\": [{\"Id\": 477917255}], \"Name\": u\"\u9636\u6bb51\", \"StartTime\": 1784858533000}, \"Name\": u\"\u9636\u6bb51\"}]
	Stages *RLProgressStages `json:"Stages,omitempty" xml:"Stages,omitempty"`
	// The step progress. Pace is calculated by the difference between two adjacent step markers. ETA = (Total - Current) × Pace.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// 1
	Step *RLProgressStep `json:"Step,omitempty" xml:"Step,omitempty"`
	// The latest generation throughput in tokens per second.
	//
	// example:
	//
	// 1200
	Throughput *float64 `json:"Throughput,omitempty" xml:"Throughput,omitempty"`
	// The training mode. Valid values: disagg (decoupled training and inference), colocate (co-located training and inference), or an empty string (unrecognized).
	//
	// example:
	//
	// disagg
	TrainMode *string `json:"TrainMode,omitempty" xml:"TrainMode,omitempty"`
	// The internal status of the trainer, including mini-batch, micro-batch, and parameter synchronization.
	//
	// if can be null:
	// true
	Trainer *RLProgressTrainer `json:"Trainer,omitempty" xml:"Trainer,omitempty"`
}

func (s GetRLTrainingProgressResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetRLTrainingProgressResponseBody) GoString() string {
	return s.String()
}

func (s *GetRLTrainingProgressResponseBody) GetBuffer() *RLProgressBuffer {
	return s.Buffer
}

func (s *GetRLTrainingProgressResponseBody) GetConfig() *RLProgressConfig {
	return s.Config
}

func (s *GetRLTrainingProgressResponseBody) GetEval() *RLProgressEval {
	return s.Eval
}

func (s *GetRLTrainingProgressResponseBody) GetFatal() []*RLProgressFatal {
	return s.Fatal
}

func (s *GetRLTrainingProgressResponseBody) GetFound() *bool {
	return s.Found
}

func (s *GetRLTrainingProgressResponseBody) GetHealthOk() *bool {
	return s.HealthOk
}

func (s *GetRLTrainingProgressResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *GetRLTrainingProgressResponseBody) GetLastLogTime() *int64 {
	return s.LastLogTime
}

func (s *GetRLTrainingProgressResponseBody) GetPhase() *string {
	return s.Phase
}

func (s *GetRLTrainingProgressResponseBody) GetPhaseTime() *int64 {
	return s.PhaseTime
}

func (s *GetRLTrainingProgressResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetRLTrainingProgressResponseBody) GetRollout() *RLProgressRollout {
	return s.Rollout
}

func (s *GetRLTrainingProgressResponseBody) GetServerNow() *int64 {
	return s.ServerNow
}

func (s *GetRLTrainingProgressResponseBody) GetSlow() *RLProgressSlow {
	return s.Slow
}

func (s *GetRLTrainingProgressResponseBody) GetStages() *RLProgressStages {
	return s.Stages
}

func (s *GetRLTrainingProgressResponseBody) GetStep() *RLProgressStep {
	return s.Step
}

func (s *GetRLTrainingProgressResponseBody) GetThroughput() *float64 {
	return s.Throughput
}

func (s *GetRLTrainingProgressResponseBody) GetTrainMode() *string {
	return s.TrainMode
}

func (s *GetRLTrainingProgressResponseBody) GetTrainer() *RLProgressTrainer {
	return s.Trainer
}

func (s *GetRLTrainingProgressResponseBody) SetBuffer(v *RLProgressBuffer) *GetRLTrainingProgressResponseBody {
	s.Buffer = v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetConfig(v *RLProgressConfig) *GetRLTrainingProgressResponseBody {
	s.Config = v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetEval(v *RLProgressEval) *GetRLTrainingProgressResponseBody {
	s.Eval = v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetFatal(v []*RLProgressFatal) *GetRLTrainingProgressResponseBody {
	s.Fatal = v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetFound(v bool) *GetRLTrainingProgressResponseBody {
	s.Found = &v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetHealthOk(v bool) *GetRLTrainingProgressResponseBody {
	s.HealthOk = &v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetJobId(v string) *GetRLTrainingProgressResponseBody {
	s.JobId = &v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetLastLogTime(v int64) *GetRLTrainingProgressResponseBody {
	s.LastLogTime = &v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetPhase(v string) *GetRLTrainingProgressResponseBody {
	s.Phase = &v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetPhaseTime(v int64) *GetRLTrainingProgressResponseBody {
	s.PhaseTime = &v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetRequestId(v string) *GetRLTrainingProgressResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetRollout(v *RLProgressRollout) *GetRLTrainingProgressResponseBody {
	s.Rollout = v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetServerNow(v int64) *GetRLTrainingProgressResponseBody {
	s.ServerNow = &v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetSlow(v *RLProgressSlow) *GetRLTrainingProgressResponseBody {
	s.Slow = v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetStages(v *RLProgressStages) *GetRLTrainingProgressResponseBody {
	s.Stages = v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetStep(v *RLProgressStep) *GetRLTrainingProgressResponseBody {
	s.Step = v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetThroughput(v float64) *GetRLTrainingProgressResponseBody {
	s.Throughput = &v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetTrainMode(v string) *GetRLTrainingProgressResponseBody {
	s.TrainMode = &v
	return s
}

func (s *GetRLTrainingProgressResponseBody) SetTrainer(v *RLProgressTrainer) *GetRLTrainingProgressResponseBody {
	s.Trainer = v
	return s
}

func (s *GetRLTrainingProgressResponseBody) Validate() error {
	if s.Buffer != nil {
		if err := s.Buffer.Validate(); err != nil {
			return err
		}
	}
	if s.Config != nil {
		if err := s.Config.Validate(); err != nil {
			return err
		}
	}
	if s.Eval != nil {
		if err := s.Eval.Validate(); err != nil {
			return err
		}
	}
	if s.Fatal != nil {
		for _, item := range s.Fatal {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Rollout != nil {
		if err := s.Rollout.Validate(); err != nil {
			return err
		}
	}
	if s.Slow != nil {
		if err := s.Slow.Validate(); err != nil {
			return err
		}
	}
	if s.Stages != nil {
		if err := s.Stages.Validate(); err != nil {
			return err
		}
	}
	if s.Step != nil {
		if err := s.Step.Validate(); err != nil {
			return err
		}
	}
	if s.Trainer != nil {
		if err := s.Trainer.Validate(); err != nil {
			return err
		}
	}
	return nil
}
