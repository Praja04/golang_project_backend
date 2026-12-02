package services

import (
	"backend-golang/models"
	"strings"
	"testing"
)

func TestCheckDivertTriggers(t *testing.T) {
	tests := []struct {
		name         string
		sensor       models.SensorPasteurisasi
		wantDivert   bool
		wantTriggers []string
	}{
		{
			name: "Normal Condition (Valve Divert = 0)",
			sensor: models.SensorPasteurisasi{
				SuhuHeating: 115.0,
				SuhuHolding: 116.0,
				Flowrate:    6000,
				TimeDivert:  0,
			},
			wantDivert:   false,
			wantTriggers: nil,
		},
		{
			name: "Temp/Flow Out of Range but Valve Divert = 0 (Not Divert)",
			sensor: models.SensorPasteurisasi{
				SuhuHeating: 105.0,
				SuhuHolding: 125.0,
				Flowrate:    8000,
				TimeDivert:  0,
			},
			wantDivert:   false,
			wantTriggers: nil,
		},
		{
			name: "Valve Divert Active (CIO40.12 = 1)",
			sensor: models.SensorPasteurisasi{
				SuhuHeating: 118.3,
				SuhuHolding: 113.7,
				Flowrate:    7078,
				TimeDivert:  1,
			},
			wantDivert:   true,
			wantTriggers: []string{"VALVE_DIVERT"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotDivert, gotTriggers, keterangan := CheckDivertTriggers(&tt.sensor)
			if gotDivert != tt.wantDivert {
				t.Errorf("CheckDivertTriggers() gotDivert = %v, want %v", gotDivert, tt.wantDivert)
			}
			if len(gotTriggers) != len(tt.wantTriggers) {
				t.Errorf("CheckDivertTriggers() triggers count = %d, want %d (triggers: %v, ket: %s)",
					len(gotTriggers), len(tt.wantTriggers), gotTriggers, keterangan)
			}
			for _, expectedTrigger := range tt.wantTriggers {
				found := false
				for _, actual := range gotTriggers {
					if actual == expectedTrigger {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("CheckDivertTriggers() expected trigger %s not found in %v", expectedTrigger, gotTriggers)
				}
			}

			if tt.wantDivert && (keterangan == "" || strings.EqualFold(keterangan, "Normal")) {
				t.Errorf("CheckDivertTriggers() expected detailed keterangan for divert, got '%s'", keterangan)
			}
		})
	}
}

func TestCheckDivertTriggersWithDynamicLimits(t *testing.T) {
	minLimit := 110.0
	maxLimit := 123.0
	maxFlow := 7700.0

	sensorClosed := models.SensorPasteurisasi{
		SuhuHeating: 109.9,
		SuhuHolding: 123.1,
		Flowrate:    8000,
		TimeDivert:  0,
	}
	isDiv, _, _ := CheckDivertTriggersWithLimits(&sensorClosed, minLimit, maxLimit, maxFlow)
	if isDiv {
		t.Errorf("Expected normal when TimeDivert=0, got divert")
	}

	sensorOpen := models.SensorPasteurisasi{
		SuhuHeating: 115.0,
		SuhuHolding: 115.0,
		Flowrate:    5000,
		TimeDivert:  1,
	}
	isDiv, trigs, _ := CheckDivertTriggersWithLimits(&sensorOpen, minLimit, maxLimit, maxFlow)
	if !isDiv || len(trigs) == 0 || trigs[0] != "VALVE_DIVERT" {
		t.Errorf("Expected VALVE_DIVERT when TimeDivert=1, got isDiv=%v, trigs=%v", isDiv, trigs)
	}
}

