package art

import "testing"

func TestEverySceneHasAShortCaption(t *testing.T) {
	for name := range scenes {
		if say := Doing[name]; say == "" || len(say) > MaxDoing {
			t.Errorf("%s: %q", name, say)
		}
	}
}
