package projects

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var ErrNotFound = errors.New("projeto não encontrado")

type Store struct{ dir string }

func NewStore(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	return &Store{dir: dir}, nil
}
func (s *Store) path(id string) string { return filepath.Join(s.dir, id+".json") }
func validID(id string) bool {
	if len(id) != 32 {
		return false
	}
	_, e := hex.DecodeString(id)
	return e == nil
}
func (s *Store) Save(p *Project) error {
	if p.ID == "" {
		b := make([]byte, 16)
		if _, e := rand.Read(b); e != nil {
			return e
		}
		p.ID = hex.EncodeToString(b)
		p.CreatedAt = time.Now().UTC()
		p.Version = 1
	} else if !validID(p.ID) {
		return ErrNotFound
	}
	p.UpdatedAt = time.Now().UTC()
	data, e := json.MarshalIndent(p, "", "  ")
	if e != nil {
		return e
	}
	tmp := s.path(p.ID) + ".tmp"
	if e = os.WriteFile(tmp, data, 0600); e != nil {
		return e
	}
	return os.Rename(tmp, s.path(p.ID))
}
func (s *Store) Get(id string) (*Project, error) {
	if !validID(id) {
		return nil, ErrNotFound
	}
	b, e := os.ReadFile(s.path(id))
	if os.IsNotExist(e) {
		return nil, ErrNotFound
	}
	if e != nil {
		return nil, e
	}
	var p Project
	if e = json.Unmarshal(b, &p); e != nil {
		return nil, e
	}
	return &p, nil
}
func (s *Store) List() ([]Project, error) {
	entries, e := os.ReadDir(s.dir)
	if e != nil {
		return nil, e
	}
	out := make([]Project, 0)
	for _, f := range entries {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".json") {
			continue
		}
		p, e := s.Get(strings.TrimSuffix(f.Name(), ".json"))
		if e == nil {
			p.HTML = ""
			out = append(out, *p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}
func (s *Store) Delete(id string) error {
	if !validID(id) {
		return ErrNotFound
	}
	e := os.Remove(s.path(id))
	if os.IsNotExist(e) {
		return ErrNotFound
	}
	return e
}
func (s *Store) SaveVersion(id string, v Version) error {
	if !validID(id) {
		return ErrNotFound
	}
	d := filepath.Join(s.dir, id+".versions")
	if e := os.MkdirAll(d, 0700); e != nil {
		return e
	}
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	return os.WriteFile(filepath.Join(d, itoa(v.Version)+".json"), b, 0600)
}
func (s *Store) Versions(id string) ([]Version, error) {
	if !validID(id) {
		return nil, ErrNotFound
	}
	d := filepath.Join(s.dir, id+".versions")
	es, e := os.ReadDir(d)
	if os.IsNotExist(e) {
		return []Version{}, nil
	}
	if e != nil {
		return nil, e
	}
	out := []Version{}
	for _, f := range es {
		b, e := os.ReadFile(filepath.Join(d, f.Name()))
		if e != nil {
			continue
		}
		var v Version
		if json.Unmarshal(b, &v) == nil {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version > out[j].Version })
	return out, nil
}
func itoa(i int) string { return fmtInt(i) }
