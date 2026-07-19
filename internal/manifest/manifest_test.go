package manifest

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Manifest_Lifecycle(t *testing.T) {
	assert := assert.New(t)

	d := t.TempDir()
	p := filepath.Join(d, "manifest.json")

	{
		// New
		m, err := New(p)
		assert.NotNil(m.Containers)
		assert.NoError(err)
		assert.Equal(0, len(m.Containers))

		// AddItem
		m.Containers.AddItem("test01", "firefox", "app", []string{
			"/path/to/test01/applications/firefox.desktop",
			"/path/to/test01/icons/pixmaps/firefox.png",
		})
		m.Containers.AddItem("test01", "/usr/bin/tig", "bin", []string{
			"/path/to/tig",
		})
		m.Containers.AddItem("test02", "/usr/bin/nvim", "bin", []string{
			"/path/to/nvim",
		})
		m.Containers.AddItem("test02", "emacs", "app", []string{
			"/path/to/test02/applications/emacs.desktop",
			"/path/to/test02/icons/pixmaps/emacs.png",
		})

		// Save
		err = m.Save()
		assert.NoError(err)
	}

	{
		// New
		m, err := New(p)
		assert.NoError(err)
		assert.Equal(2, len(m.Containers))
		assert.Equal(2, len(m.Containers["test01"]))
		assert.Equal(2, len(m.Containers["test02"]))
		assert.EqualValues(
			&Item{
				Type: "app",
				Files: []string{
					"/path/to/test01/applications/firefox.desktop",
					"/path/to/test01/icons/pixmaps/firefox.png",
				},
			}, m.Containers["test01"]["firefox"])
		assert.EqualValues(
			&Item{
				Type:  "bin",
				Files: []string{"/path/to/tig"},
			}, m.Containers["test01"]["/usr/bin/tig"])
		assert.EqualValues(
			&Item{
				Type:  "bin",
				Files: []string{"/path/to/nvim"},
			}, m.Containers["test02"]["/usr/bin/nvim"])
		assert.EqualValues(
			&Item{
				Type: "app",
				Files: []string{
					"/path/to/test02/applications/emacs.desktop",
					"/path/to/test02/icons/pixmaps/emacs.png",
				},
			}, m.Containers["test02"]["emacs"])

		// RemoveItemAll
		err = m.Containers.RemoveItemAll("test01", func(string) error { return nil })
		assert.NoError(err)
		assert.Equal(0, len(m.Containers["test01"]))
		assert.Equal(2, len(m.Containers["test02"]))
		assert.Equal(1, len(m.Containers))

		// RemoveItem
		err = m.Containers.RemoveItem("test02", "emacs", func(string) error { return nil })
		assert.NoError(err)
		assert.Equal(0, len(m.Containers["test01"]))
		assert.Equal(1, len(m.Containers["test02"]))
		assert.Equal(1, len(m.Containers))
		err = m.Containers.RemoveItem("test02", "/usr/bin/nvim", func(string) error { return nil })
		assert.NoError(err)
		assert.Equal(0, len(m.Containers["test01"]))
		assert.Equal(0, len(m.Containers["test02"]))
		assert.Equal(0, len(m.Containers))

		// Save
		err = m.Save()
		assert.NoError(err)

	}

	{
		// New
		m, err := New(p)
		assert.NoError(err)
		assert.Equal(0, len(m.Containers))
	}

}

func Test_New_failed_to_decode(t *testing.T) {
	assert := assert.New(t)

	d := t.TempDir()
	p := filepath.Join(d, "manifest.json")
	data := []byte("a")

	err := os.WriteFile(p, data, os.FileMode(os.O_CREATE))
	assert.NoError(err)

	m, err := New(p)
	assert.Nil(m)
	assert.Error(err)
}

func Test_Containers_RemoveItem_RemoveFunc(t *testing.T) {
	assert := assert.New(t)

	d := t.TempDir()
	p := filepath.Join(d, "manifest.json")

	m, _ := New(p)

	m.Containers.AddItem("test01", "brave-browser", "app", []string{
		"/path/to/test01/applications/brave-browser.desktop",
		"/path/to/test01/icons/pixmaps/brave-browser.png",
	})
	m.Containers.AddItem("test01", "brave-browser-stable", "app", []string{
		"/path/to/test01/applications/brave-browser.desktop",
		"/path/to/test01/applications/com.brave.Browser.desktop",
		"/path/to/test01/icons/pixmaps/brave-browser.png",
	})
	m.Containers.AddItem("test01", "/usr/bin/tig", "bin", []string{
		"/path/to/tig",
	})

	{
		var removed []string
		err := m.Containers.RemoveItem("test01", "brave-browser-stable", func(f string) error {
			removed = append(removed, f)
			return nil
		})
		assert.NoError(err)
		assert.ElementsMatch([]string{
			"/path/to/test01/applications/com.brave.Browser.desktop",
		}, removed)
	}
	{
		var removed []string
		err := m.Containers.RemoveItem("test01", "brave-browser", func(f string) error {
			removed = append(removed, f)
			return nil
		})
		assert.NoError(err)
		assert.ElementsMatch([]string{
			"/path/to/test01/applications/brave-browser.desktop",
			"/path/to/test01/icons/pixmaps/brave-browser.png",
		}, removed)
	}

	{
		err := m.Containers.RemoveItem("test01", "/usr/bin/tig", func(f string) error {
			return errors.New("Error!")
		})
		assert.Error(err)
		assert.NotNil(m.Containers["test01"]["/usr/bin/tig"])
	}

}

func Test_Containers_RemoveItemAll_RemoveFunc(t *testing.T) {
	assert := assert.New(t)

	d := t.TempDir()
	p := filepath.Join(d, "manifest.json")

	m, _ := New(p)

	m.Containers.AddItem("test01", "brave-browser", "app", []string{
		"/path/to/test01/applications/brave-browser.desktop",
		"/path/to/test01/icons/pixmaps/brave-browser.png",
	})
	m.Containers.AddItem("test01", "brave-browser-stable", "app", []string{
		"/path/to/test01/applications/brave-browser.desktop",
		"/path/to/test01/applications/com.brave.Browser.desktop",
		"/path/to/test01/icons/pixmaps/brave-browser.png",
	})
	m.Containers.AddItem("test02", "success-app", "bin", []string{
		"/path/to/success",
	})
	m.Containers.AddItem("test02", "failure-app", "bin", []string{
		"/path/to/failure",
	})

	{
		var removed []string
		err := m.Containers.RemoveItemAll("test01", func(f string) error {
			removed = append(removed, f)
			return nil
		})
		assert.NoError(err)
		assert.ElementsMatch([]string{
			"/path/to/test01/applications/brave-browser.desktop",
			"/path/to/test01/applications/com.brave.Browser.desktop",
			"/path/to/test01/icons/pixmaps/brave-browser.png",
		}, removed)
	}

	{
		err := m.Containers.RemoveItemAll("test02", func(f string) error {
			if f == "/path/to/failure" {
				return errors.New("Error!")
			}
			return nil
		})
		assert.Error(err)
		assert.NotNil(m.Containers["test02"]["failure-app"])
	}

}

func Test_Containers_Empty_Smoke(t *testing.T) {
	assert := assert.New(t)
	c := make(Containers)

	c.AddItem("a", "b", "c", []string{})

	err := c.RemoveItem("a", "b", func(string) error { return nil })
	assert.NoError(err)

	err = c.RemoveItemAll("a", func(string) error { return nil })
	assert.NoError(err)

	c.List("a", io.Discard, false)
	c.List("a", io.Discard, true)

	c.ListAll(io.Discard, false)
	c.ListAll(io.Discard, true)
}
