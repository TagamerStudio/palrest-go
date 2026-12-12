package palrest

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestActor_UnmarshalJSON_Null(t *testing.T) {
	var actor Actor

	dec := json.NewDecoder(strings.NewReader("null"))
	if err := dec.Decode(&actor); err != nil {
		t.Fatalf("decoding null actor failed: %v", err)
	}
	if actor.Type != "" || actor.Character != nil || actor.PalBox != nil {
		t.Fatalf("null actor should stay zeroed: %+v", actor)
	}
}

func TestActor_MarshalJSON_Consistency(t *testing.T) {
	tests := []struct {
		name          string
		actor         Actor
		wantType      string
		wantCharacter bool
		wantPalBox    bool
	}{
		{"infers character", Actor{Character: &CharacterActor{InstanceID: "char-1"}}, "Character", true, false},
		{"infers pal box", Actor{PalBox: &PalBoxActor{GuildID: "guild-1"}}, "PalBox", false, true},
		{"wrapper type wins", Actor{Type: "Character", Character: &CharacterActor{Type: "PalBox", InstanceID: "char-1"}}, "Character", true, false},
		{"type only", Actor{Type: "FutureKind"}, "FutureKind", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.actor)
			if err != nil {
				t.Fatalf("marshal actor: %v", err)
			}
			var got Actor
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("decode actor: %v", err)
			}
			if got.Type != tt.wantType || (got.Character != nil) != tt.wantCharacter || (got.PalBox != nil) != tt.wantPalBox {
				t.Fatalf("unexpected actor after round-trip: %+v", got)
			}
		})
	}
}

func TestActor_MarshalJSON_RejectsInconsistentState(t *testing.T) {
	for _, actor := range []Actor{
		{Type: "Character", Character: &CharacterActor{}, PalBox: &PalBoxActor{}},
		{Type: "PalBox", Character: &CharacterActor{}},
		{Type: "Character", PalBox: &PalBoxActor{}},
	} {
		if _, err := json.Marshal(actor); err == nil {
			t.Fatalf("expected error for inconsistent actor: %+v", actor)
		}
	}
}

func TestActor_JSONRoundTrip(t *testing.T) {
	tests := []struct {
		name    string
		payload string
	}{
		{"character", `{"Type":"Character","InstanceID":"char-1","HP":42}`},
		{"pal box", `{"Type":"PalBox","GuildID":"guild-1","LocationX":12.5}`},
		{"null", `null`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var want Actor
			if err := json.Unmarshal([]byte(tt.payload), &want); err != nil {
				t.Fatalf("decode input: %v", err)
			}
			data, err := json.Marshal(want)
			if err != nil {
				t.Fatalf("encode actor: %v", err)
			}
			var got Actor
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatalf("decode round-trip payload %s: %v", data, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("round-trip changed the actor: input %s, output %s", tt.payload, data)
			}
		})
	}
}

func TestActor_UnknownKindKeepsOnlyType(t *testing.T) {
	var actor Actor
	if err := json.Unmarshal([]byte(`{"Type":"FutureKind","Foo":1}`), &actor); err != nil {
		t.Fatalf("decode unknown actor: %v", err)
	}
	data, err := json.Marshal(actor)
	if err != nil {
		t.Fatalf("encode unknown actor: %v", err)
	}
	const want = `{"Type":"FutureKind"}`
	if string(data) != want {
		t.Fatalf("encoded actor = %s, want %s", data, want)
	}
}

func TestActor_UnmarshalJSON_ToleratesMissingType(t *testing.T) {
	for _, payload := range []string{
		`{"InstanceID":"char-1"}`,
		`{"Type":null,"InstanceID":"char-1"}`,
		`{"Type":""}`,
	} {
		var actor Actor
		if err := json.Unmarshal([]byte(payload), &actor); err != nil {
			t.Fatalf("decode %s: %v", payload, err)
		}
		if actor != (Actor{}) {
			t.Fatalf("actor with no Type should stay zeroed: %+v", actor)
		}
	}
}

func TestActor_UnmarshalJSON_NonObjectRejected(t *testing.T) {
	var actor Actor

	dec := json.NewDecoder(strings.NewReader(`123`))
	if err := dec.Decode(&actor); err == nil {
		t.Fatal("expected error for a non-object actor payload")
	}
}

func TestActor_UnmarshalJSON_CharacterDecodeError(t *testing.T) {
	var actor Actor

	dec := json.NewDecoder(strings.NewReader(`{"Type":"Character","HP":"abc"}`))
	if err := dec.Decode(&actor); err == nil {
		t.Fatal("expected error for a character actor with a wrong field type")
	}
}

func TestActor_UnmarshalJSON_PalBoxDecodeError(t *testing.T) {
	var actor Actor

	dec := json.NewDecoder(strings.NewReader(`{"Type":"PalBox","GuildID":123}`))
	if err := dec.Decode(&actor); err == nil {
		t.Fatal("expected error for a pal box actor with a wrong field type")
	}
}

func TestActor_UnmarshalJSON_NullResetsState(t *testing.T) {
	actor := Actor{}

	dec := json.NewDecoder(strings.NewReader(`{"Type":"Character","InstanceID":"char-1"}`))
	if err := dec.Decode(&actor); err != nil {
		t.Fatalf("first decode failed: %v", err)
	}

	dec = json.NewDecoder(strings.NewReader(`null`))
	if err := dec.Decode(&actor); err != nil {
		t.Fatalf("null decode failed: %v", err)
	}
	if actor.Type != "" || actor.Character != nil || actor.PalBox != nil {
		t.Fatalf("null actor should reset all fields: %+v", actor)
	}
}

func TestActor_UnmarshalJSON_ResetsPointers(t *testing.T) {
	actor := Actor{}

	dec := json.NewDecoder(strings.NewReader(`{"Type":"Character","InstanceID":"char-1"}`))
	if err := dec.Decode(&actor); err != nil {
		t.Fatalf("first decode failed: %v", err)
	}
	if actor.Character == nil {
		t.Fatal("expected character actor after first decode")
	}

	dec = json.NewDecoder(strings.NewReader(`{"Type":"FutureKind","Whatever":1}`))
	if err := dec.Decode(&actor); err != nil {
		t.Fatalf("second decode failed: %v", err)
	}
	if actor.Character != nil || actor.PalBox != nil {
		t.Fatalf("stale pointers after unknown type: %+v", actor)
	}

	dec = json.NewDecoder(strings.NewReader(`{"Type":"PalBox","GuildID":"guild-2"}`))
	if err := dec.Decode(&actor); err != nil {
		t.Fatalf("third decode failed: %v", err)
	}
	if actor.PalBox == nil {
		t.Fatal("expected pal box actor after third decode")
	}
}
