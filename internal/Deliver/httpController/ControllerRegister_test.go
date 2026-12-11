package httpController

import (
	"Kaban/internal/Deliver/httpController/httpData"
	"Kaban/internal/DomainLevel"
	"Kaban/internal/Drivers/Parsers"
	"Kaban/internal/Service/Application"
	"Kaban/internal/Service/Application/testFunctions"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterController_Register(t *testing.T) {
	type fields struct {
		Session Session
		Decoder DomainLevel.Decoder
		App     Application.RegisterApplication
	}
	type args struct {
		W http.ResponseWriter
		R *http.Request
	}

	defaultFields := fields{
		Session: newSessionTest(0),
		Decoder: Parsers.GetNewParsing(),
		App:     testFunctions.GetTestRegister(),
	}
	defaultArgs := args{
		W: httptest.NewRecorder(),
		R: httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/target", bytes.NewReader(func() []byte {
			data := httpData.RegisterData{
				Name:     "pavlo",
				Email:    "pavloo@gmail.com",
				Password: []byte("DataDataData"),
			}
			v, _ := json.Marshal(data)
			return v
		}())),
	}
	tests := []struct {
		name      string
		fields    fields
		args      args
		wantError bool
	}{
		{
			name:      "test1",
			fields:    defaultFields,
			args:      defaultArgs,
			wantError: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			D := RegisterController{
				Session: tt.fields.Session,
				Decoder: tt.fields.Decoder,
				App:     tt.fields.App,
			}
			D.Register(tt.args.W, tt.args.R)

			var answer AnswerRegister
			recorder := tt.args.W.(*httptest.ResponseRecorder)
			if err := json.NewDecoder(recorder.Body).Decode(&answer); err != nil {
				t.Errorf("Register() got error = %v", err)
				return
			}
			if (answer.Error != "") != tt.wantError {
				t.Errorf("Register() wantError = %v but got error = %v", tt.wantError, answer.Error)
				return
			}
		})
	}
}
