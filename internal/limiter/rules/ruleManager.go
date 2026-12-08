package rules

import (
	"log"
	"sync"
	"time"
)

type Manager struct {
	mu     sync.RWMutex
	config RuleConfig
	path   string
}

func CreateManager(path string) (*Manager, error) {
	config, err := LoadRules(path)
	if err != nil {
		return nil, err
	}
	return &Manager{
		config: *config,
		path:   path,
	}, nil

}
func (m *Manager) GetRules() []Rule{
	m.mu.RLock()
	defer m.mu.RUnlock()

	return append([]Rule(nil),m.config.Rules...)
}

func (m *Manager) ReloadRules() error{
	config,err:=LoadRules(m.path)
	if err!=nil{
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	m.config=*config
	return nil
}

func (m *Manager) StartReloadWorker(interval time.Duration, stop <- chan struct{}){
	ticker:=time.NewTicker(interval)  // creates a signal every interval defined
	defer ticker.Stop()
	go func(){
		for{
			select{
			case <-ticker.C:
				if err:=m.ReloadRules();  err!=nil{
                   log.Fatal(err)
				}
			case <-stop:
				return 	
			}
		}

	}()
}
