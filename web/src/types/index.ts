export interface Repo {
  id: string;
  url: string;
  name: string;
  domain: string;
  layers: Layers;
  updated_at: string;
  updated_by: string;
}

export interface Layers {
  rules: RulesLayer;
  patterns: PatternsLayer;
  knowledge: KnowledgeLayer;
  specs: SpecsLayer;
}

export interface RulesLayer {
  content: string;
  updated_at: string;
}

export interface PatternsLayer {
  items: Pattern[] | null;
  updated_at: string;
}

export interface Pattern {
  id: string;
  name: string;
  description: string;
  files: Record<string, string>;
}

export interface KnowledgeLayer {
  items: KnowledgeItem[] | null;
  updated_at: string;
}

export interface KnowledgeItem {
  id: string;
  type: 'pitfall' | 'decision' | 'faq';
  title: string;
  content: string;
  tags: string[];
  status: 'auto' | 'pending' | 'approved';
  hit_count: number;
  useful_count: number;
  created_at: string;
}

export interface SpecsLayer {
  items: Spec[] | null;
  updated_at: string;
}

export interface Spec {
  id: string;
  title: string;
  content: string;
  status: 'active' | 'archived';
  created_at: string;
}
