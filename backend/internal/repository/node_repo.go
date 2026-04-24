package repository

import (
	"interactive-story/internal/domain"

	"github.com/jmoiron/sqlx"
)

type NodeRepository interface {
	Create(node *domain.StoryNode) error
	GetByID(id int64) (*domain.StoryNode, error)
	GetRoot(storyID int64) (*domain.StoryNode, error)
	ListByStory(storyID int64) ([]domain.StoryNode, error)
	Update(node *domain.StoryNode) error
	Delete(id int64) error
	BulkUpsert(storyID int64, nodes []domain.StoryNode) error
}

type nodeRepo struct {
	db *sqlx.DB
}

func NewNodeRepository(db *sqlx.DB) NodeRepository {
	return &nodeRepo{db: db}
}

func (r *nodeRepo) Create(n *domain.StoryNode) error {
	result, err := r.db.Exec(
		`INSERT INTO story_nodes (story_id, node_key, narrative, image_url, image_prompt, is_root, position_x, position_y, metadata)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		n.StoryID, n.NodeKey, n.Narrative, n.ImageURL, n.ImagePrompt, n.IsRoot, n.PositionX, n.PositionY, n.Metadata,
	)
	if err != nil {
		return err
	}
	n.ID, err = result.LastInsertId()
	return err
}

func (r *nodeRepo) GetByID(id int64) (*domain.StoryNode, error) {
	var n domain.StoryNode
	err := r.db.Get(&n, `SELECT * FROM story_nodes WHERE id = ?`, id)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *nodeRepo) GetRoot(storyID int64) (*domain.StoryNode, error) {
	var n domain.StoryNode
	err := r.db.Get(&n, `SELECT * FROM story_nodes WHERE story_id = ? AND is_root = 1 LIMIT 1`, storyID)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *nodeRepo) ListByStory(storyID int64) ([]domain.StoryNode, error) {
	var nodes []domain.StoryNode
	err := r.db.Select(&nodes, `SELECT * FROM story_nodes WHERE story_id = ? ORDER BY id`, storyID)
	return nodes, err
}

func (r *nodeRepo) Update(n *domain.StoryNode) error {
	_, err := r.db.Exec(
		`UPDATE story_nodes SET node_key=?, narrative=?, image_url=?, image_prompt=?, is_root=?, position_x=?, position_y=?, metadata=? WHERE id=?`,
		n.NodeKey, n.Narrative, n.ImageURL, n.ImagePrompt, n.IsRoot, n.PositionX, n.PositionY, n.Metadata, n.ID,
	)
	return err
}

func (r *nodeRepo) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM story_nodes WHERE id = ?`, id)
	return err
}

func (r *nodeRepo) BulkUpsert(storyID int64, nodes []domain.StoryNode) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Delete nodes not in the new set
	if len(nodes) > 0 {
		ids := make([]int64, 0, len(nodes))
		for _, n := range nodes {
			if n.ID > 0 {
				ids = append(ids, n.ID)
			}
		}
		if len(ids) > 0 {
			query, args, _ := sqlx.In(`DELETE FROM story_nodes WHERE story_id = ? AND id NOT IN (?)`, storyID, ids)
			query = tx.Rebind(query)
			if _, err := tx.Exec(query, args...); err != nil {
				return err
			}
		} else {
			if _, err := tx.Exec(`DELETE FROM story_nodes WHERE story_id = ?`, storyID); err != nil {
				return err
			}
		}
	}

	for i := range nodes {
		n := &nodes[i]
		n.StoryID = storyID
		if n.ID > 0 {
			_, err := tx.Exec(
				`UPDATE story_nodes SET node_key=?, narrative=?, image_url=?, image_prompt=?, is_root=?, position_x=?, position_y=?, metadata=? WHERE id=? AND story_id=?`,
				n.NodeKey, n.Narrative, n.ImageURL, n.ImagePrompt, n.IsRoot, n.PositionX, n.PositionY, n.Metadata, n.ID, storyID,
			)
			if err != nil {
				return err
			}
		} else {
			result, err := tx.Exec(
				`INSERT INTO story_nodes (story_id, node_key, narrative, image_url, image_prompt, is_root, position_x, position_y, metadata) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				storyID, n.NodeKey, n.Narrative, n.ImageURL, n.ImagePrompt, n.IsRoot, n.PositionX, n.PositionY, n.Metadata,
			)
			if err != nil {
				return err
			}
			n.ID, err = result.LastInsertId()
			if err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}
