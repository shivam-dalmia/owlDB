package auth

import (
	"testing"
)

func TestAuthAddUser(t *testing.T) {
	a := NewEAuth()
	tok := a.AddUser("elon musk")
	user, good := a.CheckToken(tok)
	if user != "elon musk" || !good {
		t.Errorf("Failed User:%s Good: %v", user, good)
	}
}

func TestAuthAddUsers(t *testing.T) {
	a := NewEAuth()
	tok := a.AddUser("tswizzle")
	tok2 := a.AddUser("killatrav")
	user, good := a.CheckToken(tok)
	if user != "tswizzle" || !good {
		t.Errorf("Failed User:%s Good: %v", user, good)
	}
	user, good = a.CheckToken(tok2)
	if user != "killatrav" || !good {
		t.Errorf("Failed User:%s Good: %v", user, good)
	}
}

func TestAuthBadUser(t *testing.T) {
	a := NewEAuth()
	user, good := a.CheckToken("not in")
	if good {
		t.Errorf("Failed User:%s Good: %v", user, good)
	}

}

func TestAuthDeleteUser(t *testing.T) {
	a := NewEAuth()
	tok := a.AddUser("tswizzle")
	tok2 := a.AddUser("killatrav")
	user, good := a.CheckToken(tok)
	if user != "tswizzle" || !good {
		t.Errorf("Failed User:%s Good: %v", user, good)
	}
	user, good = a.CheckToken(tok2)
	if user != "killatrav" || !good {
		t.Errorf("Failed User:%s Good: %v", user, good)
	}
	a.Delete(tok)
	user, good = a.CheckToken(tok)
	if good {
		t.Errorf("Failed User:%s Good: %v", user, good)
	}
}
func TestAuthTimeoutUser(t *testing.T) {
	a := NewEAuth()
	tok := a.AddUser("tswizzle")
	tok2 := a.AddUser("killatrav")
	user, good := a.CheckToken(tok)
	if user != "tswizzle" || !good {
		t.Errorf("Failed User:%s Good: %v", user, good)
	}
	user, good = a.CheckToken(tok2)
	if user != "killatrav" || !good {
		t.Errorf("Failed User:%s Good: %v", user, good)
	}
	a.testFastForward()
	user, good = a.CheckToken(tok)
	if good {
		t.Errorf("Failed User:%s Good: %v", user, good)
	}
}

func TestAuthLoadUser(t *testing.T) {
	a := NewEAuth()
	err := a.LoadTokens("./toks.json")
	if err != nil {
		t.Error(err.Error())
		return
	}
	user, good := a.CheckToken("bakercomesfirst")
	if user != "eric" || !good {
		t.Errorf("Failed User:%s Good: %v", user, good)
	}
}
func TestAuthLoadBad(t *testing.T) {
	a := NewEAuth()
	err := a.LoadTokens("./toksbad.json")
	if err == nil {
		t.Error("No load error")
		return
	}
}
