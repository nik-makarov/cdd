package platform

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// CopyPlan collects conflict decisions before the confirmed transfer reads any files.
type CopyPlan struct {
	CopyItem
	conflicts, copies, merged []CopyItem
	alternates                []string
	reviewErr                 error
}

func PrepareCopy(source, dir string) (*CopyPlan, error) {
	dirInfo, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if !filepath.IsAbs(dir) || !dirInfo.IsDir() {
		return nil, errors.New("Choose a destination folder")
	}
	item, err := inspectCopy(source, dir, dirInfo)
	if err != nil {
		return nil, err
	}
	if _, err := item.validate(); err != nil {
		return nil, err
	}
	if item.existing != nil {
		parent, err := os.Stat(filepath.Dir(source))
		if err != nil {
			return nil, err
		}
		if os.SameFile(parent, item.dirInfo) {
			if err := item.keepBoth(false); err != nil {
				return nil, err
			}
		}
	}
	p := &CopyPlan{CopyItem: item}
	p.add(item)
	return p, nil
}

func (p *CopyPlan) add(item CopyItem) {
	if item.existing == nil {
		p.copies = append(p.copies, item)
	} else {
		p.conflicts = append(p.conflicts, item)
	}
}

func (p *CopyPlan) Conflict() *CopyItem {
	if len(p.conflicts) == 0 {
		return nil
	}
	return &p.conflicts[0]
}

func (p *CopyPlan) AlternatePaths() []string { return p.alternates }
func (p *CopyPlan) Empty() bool              { return len(p.copies) == 0 && len(p.conflicts) == 0 }

type PasteChoice string

const (
	Merge    PasteChoice = "merge"
	MergeAll PasteChoice = "merge-all"
	KeepBoth PasteChoice = "keep-both"
	Skip     PasteChoice = "skip"
	SkipAll  PasteChoice = "skip-all"
)

func (p *CopyPlan) Resolve(ctx context.Context, choice PasteChoice) (err error) {
	if p.reviewErr != nil {
		return p.reviewErr
	}
	defer func() { p.reviewErr = err }()
	conflict := p.Conflict()
	if conflict == nil {
		return errors.New("No paste conflict to resolve")
	}
	item := *conflict
	p.conflicts = p.conflicts[1:]
	switch choice {
	case Skip:
	case SkipAll:
		p.conflicts = nil
	case KeepBoth:
		root := item.source == p.source
		if err := item.keepBoth(!root); err != nil {
			return err
		}
		if root {
			p.CopyItem = item
		} else {
			p.alternates = append(p.alternates, item.destination)
		}
		p.add(item)
	case Merge, MergeAll:
		if err := p.expand(ctx, item); err != nil {
			return err
		}
		if choice == MergeAll {
			// Expanding a folder can enqueue more folder and file conflicts.
			var files []CopyItem
			for len(p.conflicts) > 0 {
				if err := ctx.Err(); err != nil {
					return err
				}
				next := p.conflicts[0]
				p.conflicts = p.conflicts[1:]
				if next.CanMerge() {
					if err := p.expand(ctx, next); err != nil {
						return err
					}
				} else {
					files = append(files, next)
				}
			}
			p.conflicts = files
		}
	default:
		return errors.New("Unknown paste conflict choice")
	}
	return nil
}

func (p *CopyPlan) expand(ctx context.Context, item CopyItem) error {
	if !item.CanMerge() {
		return errors.New("Only two folders can be merged")
	}
	if err := item.checkMerge(); err != nil {
		return err
	}
	children, err := os.ReadDir(item.source)
	if err != nil {
		return err
	}
	for _, child := range children {
		if err := ctx.Err(); err != nil {
			return err
		}
		part, err := inspectCopy(filepath.Join(item.source, child.Name()), item.destination, item.existing)
		if err != nil {
			return err
		}
		p.add(part)
	}
	p.merged = append(p.merged, item)
	return nil
}

func (p CopyItem) checkMerge() error {
	if _, err := p.validate(); err != nil {
		return err
	}
	target, err := os.Lstat(p.destination)
	if err != nil {
		return err
	}
	if !os.SameFile(p.existing, target) {
		return errors.New("Merge destination changed. Paste again to review the new path")
	}
	// Merging up into an ancestor could write back into the source tree.
	dir, err := filepath.EvalSymlinks(p.source)
	if err != nil {
		return err
	}
	overlap, err := hasAncestor(dir, target)
	if err != nil {
		return err
	}
	if overlap {
		return errors.New("Cannot merge overlapping folders")
	}
	return nil
}

func (p *CopyPlan) Run(ctx context.Context) error {
	if p.reviewErr != nil {
		return p.reviewErr
	}
	if p.Conflict() != nil {
		return errors.New("Review name conflicts before pasting")
	}
	for _, folder := range p.merged {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := folder.checkMerge(); err != nil {
			return err
		}
	}
	for i, item := range p.copies {
		if err := item.copy(ctx); err != nil {
			if i > 0 {
				return fmt.Errorf("Paste stopped at %q (%d already copied): %w", item.destination, i, err)
			}
			return err
		}
	}
	return nil
}
