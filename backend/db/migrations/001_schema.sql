-- Question Bank Management System Schema
-- PostgreSQL Migration v001

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ============================================
-- Taxonomies: Subject > Topic hierarchy
-- ============================================
CREATE TABLE taxonomies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    type VARCHAR(50) NOT NULL CHECK (type IN ('subject', 'topic')),
    parent_id UUID REFERENCES taxonomies(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(name, type, parent_id)
);

-- ============================================
-- Questions: Core entity with JSONB content
-- ============================================
CREATE TABLE questions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(500) NOT NULL,
    content JSONB NOT NULL,  -- Stores mixed content blocks
    question_type VARCHAR(50) NOT NULL CHECK (question_type IN ('multiple_choice', 'essay', 'fill_blank')),
    difficulty VARCHAR(20) NOT NULL CHECK (difficulty IN ('easy', 'medium', 'hard')),
    explanation JSONB,  -- Optional solution explanation with LaTeX
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- ============================================
-- Question Options: For multiple choice questions
-- ============================================
CREATE TABLE question_options (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    content JSONB NOT NULL,  -- Can contain LaTeX
    is_correct BOOLEAN NOT NULL DEFAULT FALSE,
    order_index INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- ============================================
-- Question Tags: Many-to-many relationship
-- ============================================
CREATE TABLE question_tags (
    question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    taxonomy_id UUID NOT NULL REFERENCES taxonomies(id) ON DELETE CASCADE,
    PRIMARY KEY (question_id, taxonomy_id)
);

-- ============================================
-- Indexes for performance
-- ============================================
CREATE INDEX idx_questions_type ON questions(question_type);
CREATE INDEX idx_questions_difficulty ON questions(difficulty);
CREATE INDEX idx_questions_created ON questions(created_at DESC);
CREATE INDEX idx_question_tags_taxonomy ON question_tags(taxonomy_id);
CREATE INDEX idx_question_options_question ON question_options(question_id);
CREATE INDEX idx_taxonomies_parent ON taxonomies(parent_id);
CREATE INDEX idx_taxonomies_type ON taxonomies(type);

-- ============================================
-- Seed Data: Sample subjects and topics
-- ============================================
INSERT INTO taxonomies (name, type, parent_id) VALUES
('Mathematics', 'subject', NULL),
('Physics', 'subject', NULL);

-- Get the IDs for parent subjects
DO $$
DECLARE
    math_id UUID;
    physics_id UUID;
BEGIN
    SELECT id INTO math_id FROM taxonomies WHERE name = 'Mathematics' AND type = 'subject';
    SELECT id INTO physics_id FROM taxonomies WHERE name = 'Physics' AND type = 'subject';
    
    -- Math topics
    INSERT INTO taxonomies (name, type, parent_id) VALUES
    ('Calculus', 'topic', math_id),
    ('Linear Algebra', 'topic', math_id),
    ('Differential Equations', 'topic', math_id),
    ('Probability & Statistics', 'topic', math_id);
    
    -- Physics topics
    INSERT INTO taxonomies (name, type, parent_id) VALUES
    ('Mechanics', 'topic', physics_id),
    ('Thermodynamics', 'topic', physics_id),
    ('Electromagnetism', 'topic', physics_id),
    ('Quantum Physics', 'topic', physics_id),
    ('Optics', 'topic', physics_id);
END $$;
