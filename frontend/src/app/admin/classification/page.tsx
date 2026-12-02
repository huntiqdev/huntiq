'use client';

import { useState, useEffect, useCallback } from 'react';
import { api } from '@/lib/api';
import { useAuth } from '@/context/AuthContext';
import {
  ClassificationScheme,
  PlacementTreeNode,
  ClassificationRelationship
} from '@/lib/api/classification';
import {
  FolderTree,
  Layers,
  RefreshCw,
  Tag,
  ChevronRight,
  ChevronDown,
  ArrowRight,
  Sliders,
  CheckCircle2,
  Info,
  Plus,
  Trash2,
  Languages,
  X,
} from 'lucide-react';
import { Button } from '@/components/ui/Button';
import { Spinner } from '@/components/ui/Spinner';

interface AliasItem {
  id: number;
  category_id: number;
  alias: string;
  normalized_alias: string;
  language: string;
  created_at: string;
}

export default function AdminClassificationPage() {
  const { user } = useAuth();
  const [schemes, setSchemes] = useState<ClassificationScheme[]>([]);
  const [selectedScheme, setSelectedScheme] = useState<string>('SYS_TOOLS');
  const [tree, setTree] = useState<PlacementTreeNode[]>([]);
  const [loading, setLoading] = useState<boolean>(true);
  const [treeLoading, setTreeLoading] = useState<boolean>(false);
  const [selectedNode, setSelectedNode] = useState<PlacementTreeNode | null>(null);
  const [effectiveAttributes, setEffectiveAttributes] = useState<any[]>([]);
  const [attrLoading, setAttrLoading] = useState<boolean>(false);
  const [relationships, setRelationships] = useState<ClassificationRelationship[]>([]);
  const [aliases, setAliases] = useState<AliasItem[]>([]);
  const [aliasInput, setAliasInput] = useState('');
  const [aliasLang, setAliasLang] = useState<'en' | 'am' | 'om' | 'ti'>('en');
  const [aliasBusy, setAliasBusy] = useState(false);
  const [expandedNodes, setExpandedNodes] = useState<Set<number>>(new Set());

  // Concept + Placement creation modal
  const [showConceptModal, setShowConceptModal] = useState(false);
  const [conceptForm, setConceptForm] = useState({
    canonical_name: '',
    name_en: '',
    name_am: '',
    name_om: '',
    name_ti: '',
    concept_type: 'PRODUCT' as const,
    role: 'CATEGORY' as const,
  });
  const [creatingConcept, setCreatingConcept] = useState(false);
  const [feedback, setFeedback] = useState<{ type: 'ok' | 'err'; msg: string } | null>(null);

  // Load active schemes
  useEffect(() => {
    async function loadSchemes() {
      try {
        const data = await api.getSchemes('ACTIVE');
        setSchemes(data || []);
        if (data && data.length > 0 && !selectedScheme) {
          setSelectedScheme(data[0].code);
        }
      } catch (err) {
        console.error('Failed to load schemes:', err);
      } finally {
        setLoading(false);
      }
    }
    loadSchemes();
  }, [selectedScheme]);

  // Load tree when selectedScheme changes
  const loadTree = useCallback(async (code: string) => {
    setTreeLoading(true);
    try {
      const data = await api.getTree(code, 'en', 6);
      setTree(data || []);
      if (data && data.length > 0) {
        setExpandedNodes(new Set(data.map((d: PlacementTreeNode) => d.id)));
      }
    } catch (err) {
      console.error('Failed to load tree:', err);
      setTree([]);
    } finally {
      setTreeLoading(false);
    }
  }, []);

  useEffect(() => {
    if (selectedScheme) {
      loadTree(selectedScheme);
      setSelectedNode(null);
      setEffectiveAttributes([]);
      setAliases([]);
    }
  }, [selectedScheme, loadTree]);

  const loadAliases = useCallback(async (catId: number) => {
    try {
      const list = await api.getCategoryAliases(catId);
      setAliases(Array.isArray(list) ? list : []);
    } catch {
      setAliases([]);
    }
  }, []);

  // Load attributes, relationships, and aliases when selectedNode changes
  useEffect(() => {
    if (!selectedNode) {
      setEffectiveAttributes([]);
      setRelationships([]);
      setAliases([]);
      return;
    }
    setAttrLoading(true);

    api.getEffectiveAttributes(selectedNode.id)
      .then(attrs => setEffectiveAttributes(attrs || []))
      .catch(() => setEffectiveAttributes([]))
      .finally(() => setAttrLoading(false));

    if (selectedNode.concept_id) {
      api.getRelationships(selectedNode.concept_id)
        .then((rels: ClassificationRelationship[]) => setRelationships(rels || []))
        .catch(() => setRelationships([]));
      loadAliases(selectedNode.concept_id);
    }
  }, [selectedNode, loadAliases]);

  const handleAddAlias = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!user?.token || !selectedNode || !aliasInput.trim()) return;
    setAliasBusy(true);
    setFeedback(null);
    try {
      await api.adminAddCategoryAlias(selectedNode.concept_id || selectedNode.id, {
        alias: aliasInput.trim(),
        language: aliasLang,
      }, user.token);
      setAliasInput('');
      await loadAliases(selectedNode.concept_id || selectedNode.id);
      setFeedback({ type: 'ok', msg: 'Synonym alias added successfully.' });
    } catch (err: any) {
      setFeedback({ type: 'err', msg: err?.message || 'Failed to add alias' });
    } finally {
      setAliasBusy(false);
    }
  };

  const handleDeleteAlias = async (aliasId: number) => {
    if (!user?.token || !selectedNode) return;
    setAliasBusy(true);
    try {
      await api.adminDeleteCategoryAlias(selectedNode.concept_id || selectedNode.id, aliasId, user.token);
      await loadAliases(selectedNode.concept_id || selectedNode.id);
    } catch (err: any) {
      setFeedback({ type: 'err', msg: err?.message || 'Failed to delete alias' });
    } finally {
      setAliasBusy(false);
    }
  };

  const handleCreateConcept = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!user?.token || !conceptForm.name_en.trim()) return;
    setCreatingConcept(true);
    setFeedback(null);
    try {
      const scheme = schemes.find(s => s.code === selectedScheme);
      const concept = await api.adminCreateConcept({
        canonical_name: conceptForm.canonical_name.trim() || conceptForm.name_en.trim(),
        name_en: conceptForm.name_en.trim(),
        name_am: conceptForm.name_am.trim() || undefined,
        name_om: conceptForm.name_om.trim() || undefined,
        name_ti: conceptForm.name_ti.trim() || undefined,
        concept_type: conceptForm.concept_type,
        status: 'ACTIVE',
      }, user.token);
      if (scheme && concept?.id) {
        const slug = conceptForm.name_en.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '');
        await api.adminCreatePlacement({
          scheme_id: scheme.id,
          concept_id: concept.id,
          parent_placement_id: selectedNode?.id,
          role: conceptForm.role,
          slug: `${slug}-${Date.now()}`,
          is_leaf: true,
          is_active: true,
          status: 'PUBLISHED',
        }, user.token);
      }
      setShowConceptModal(false);
      setConceptForm({
        canonical_name: '',
        name_en: '',
        name_am: '',
        name_om: '',
        name_ti: '',
        concept_type: 'PRODUCT',
        role: 'CATEGORY',
      });
      await loadTree(selectedScheme);
      setFeedback({ type: 'ok', msg: 'Classification concept and placement created.' });
    } catch (err: any) {
      setFeedback({ type: 'err', msg: err?.message || 'Failed to create concept' });
    } finally {
      setCreatingConcept(false);
    }
  };

  const toggleExpand = (id: number) => {
    setExpandedNodes(prev => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const renderTreeNode = (node: PlacementTreeNode) => {
    const isExpanded = expandedNodes.has(node.id);
    const isSelected = selectedNode?.id === node.id;
    const hasChildren = node.children && node.children.length > 0;

    return (
      <div key={node.id} className="select-none">
        <div
          onClick={() => setSelectedNode(node)}
          className={`flex items-center gap-2 py-1.5 px-2 rounded-lg cursor-pointer text-sm transition-all ${
            isSelected
              ? 'bg-orange-500/10 text-orange-600 dark:text-orange-400 font-semibold'
              : 'hover:bg-zinc-100 dark:hover:bg-zinc-800 text-zinc-700 dark:text-zinc-300'
          }`}
          style={{ paddingLeft: `${node.depth * 14 + 8}px` }}
        >
          {hasChildren ? (
            <button
              type="button"
              onClick={(e) => {
                e.stopPropagation();
                toggleExpand(node.id);
              }}
              className="p-0.5 hover:bg-zinc-200 dark:hover:bg-zinc-700 rounded text-zinc-400"
            >
              {isExpanded ? <ChevronDown className="w-3.5 h-3.5" /> : <ChevronRight className="w-3.5 h-3.5" />}
            </button>
          ) : (
            <span className="w-4" />
          )}

          <span className="text-xs px-1.5 py-0.5 rounded font-mono font-bold bg-zinc-200/60 dark:bg-zinc-800 text-zinc-600 dark:text-zinc-400">
            L{node.depth}
          </span>

          <span className="truncate">{node.name || node.name_en || node.slug}</span>

          {node.role && (
            <span className="ml-auto text-[10px] uppercase font-bold tracking-wider px-1.5 py-0.5 rounded bg-zinc-100 dark:bg-zinc-800 text-zinc-500">
              {node.role}
            </span>
          )}
        </div>

        {hasChildren && isExpanded && (
          <div>
            {node.children.map(renderTreeNode)}
          </div>
        )}
      </div>
    );
  };

  if (loading) {
    return (
      <div className="flex h-96 items-center justify-center">
        <Spinner size={36} />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header bar */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-b border-zinc-200 dark:border-zinc-800 pb-5">
        <div>
          <h1 className="text-2xl font-black text-zinc-900 dark:text-zinc-100 flex items-center gap-2">
            <FolderTree className="w-6 h-6 text-orange-500" />
            Universal Classification Platform
          </h1>
          <p className="text-sm text-zinc-500 mt-1">
            Database-driven taxonomy, canonical concepts, multilingual aliases, inherited attributes &amp; relationships.
          </p>
        </div>

        <div className="flex items-center gap-2.5 flex-wrap">
          <Button
            size="sm"
            onClick={() => setShowConceptModal(true)}
            className="flex items-center gap-1.5 bg-[#1769E0] hover:bg-[#1055BD] text-white"
          >
            <Plus className="w-4 h-4" />
            New Concept
          </Button>
          <Button
            size="sm"
            variant="secondary"
            onClick={() => loadTree(selectedScheme)}
            className="flex items-center gap-2"
          >
            <RefreshCw className="w-4 h-4" />
            Refresh
          </Button>
        </div>
      </div>

      {feedback && (
        <div className={`px-4 py-2.5 rounded-xl text-xs font-semibold border ${
          feedback.type === 'ok'
            ? 'bg-emerald-50 dark:bg-emerald-950/30 border-emerald-200 dark:border-emerald-800 text-emerald-700 dark:text-emerald-300'
            : 'bg-red-50 dark:bg-red-950/30 border-red-200 dark:border-red-800 text-red-700 dark:text-red-300'
        }`}>
          {feedback.msg}
        </div>
      )}

      {/* Scheme Selector Tabs */}
      <div className="flex flex-wrap gap-2">
        {schemes.map(s => (
          <button
            key={s.code}
            type="button"
            onClick={() => setSelectedScheme(s.code)}
            className={`px-3.5 py-2 rounded-xl text-xs font-bold transition-all flex items-center gap-2 ${
              selectedScheme === s.code
                ? 'bg-orange-500 text-white shadow-md shadow-orange-500/20'
                : 'bg-zinc-100 dark:bg-zinc-800 hover:bg-zinc-200 dark:hover:bg-zinc-700 text-zinc-700 dark:text-zinc-300'
            }`}
          >
            <Layers className="w-3.5 h-3.5" />
            {s.name_en}
            <span className="text-[10px] opacity-75 font-mono">({s.code})</span>
          </button>
        ))}
      </div>

      {/* Main Grid: Left Tree, Right Detail Panel */}
      <div className="grid grid-cols-1 lg:grid-cols-12 gap-6">
        {/* Left Column: Placement Tree */}
        <div className="lg:col-span-6 bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl p-4 shadow-sm flex flex-col h-[700px]">
          <div className="flex items-center justify-between pb-3 border-b border-zinc-100 dark:border-zinc-800 mb-3">
            <div className="flex items-center gap-2">
              <FolderTree className="w-4 h-4 text-orange-500" />
              <h2 className="text-sm font-bold text-zinc-900 dark:text-zinc-100">
                Hierarchy Tree (Depth 0 - 6)
              </h2>
            </div>
            <span className="text-xs text-zinc-400 font-mono">
              {tree.length} Root Placements
            </span>
          </div>

          <div className="flex-1 overflow-y-auto pr-1">
            {treeLoading ? (
              <div className="flex h-64 items-center justify-center">
                <Spinner size={24} />
              </div>
            ) : tree.length === 0 ? (
              <div className="text-center py-16 text-zinc-400 text-sm">
                No placements found for this scheme.
              </div>
            ) : (
              <div className="space-y-0.5">
                {tree.map(renderTreeNode)}
              </div>
            )}
          </div>
        </div>

        {/* Right Column */}
        <div className="lg:col-span-6 space-y-6">
          {selectedNode ? (
            <>
              {/* Concept / Placement Meta Box */}
              <div className="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl p-5 shadow-sm space-y-4">
                <div className="flex items-start justify-between gap-3">
                  <div>
                    <div className="flex items-center gap-2">
                      <span className="text-xs font-mono font-bold px-2 py-0.5 rounded bg-orange-100 dark:bg-orange-900/30 text-orange-600 dark:text-orange-400">
                        Layer {selectedNode.depth} • {selectedNode.role}
                      </span>
                      {selectedNode.is_leaf && (
                        <span className="text-xs font-semibold px-2 py-0.5 rounded bg-emerald-100 dark:bg-emerald-900/30 text-emerald-600 dark:text-emerald-400 flex items-center gap-1">
                          <CheckCircle2 className="w-3 h-3" /> Leaf Node
                        </span>
                      )}
                    </div>
                    <h3 className="text-lg font-black text-zinc-900 dark:text-zinc-100 mt-1">
                      {selectedNode.name || selectedNode.name_en}
                    </h3>
                  </div>
                  <span className="text-xs font-mono text-zinc-400">
                    ID: #{selectedNode.id}
                  </span>
                </div>

                <div className="grid grid-cols-2 gap-3 text-xs border-t border-zinc-100 dark:border-zinc-800 pt-3">
                  <div>
                    <span className="text-zinc-400 block">Slug Path</span>
                    <span className="font-mono text-zinc-700 dark:text-zinc-300 truncate block">
                      {selectedNode.path || `/${selectedNode.slug}`}
                    </span>
                  </div>
                  <div>
                    <span className="text-zinc-400 block">Concept Type</span>
                    <span className="font-semibold text-zinc-700 dark:text-zinc-300">
                      {selectedNode.concept_type || 'PRODUCT'}
                    </span>
                  </div>
                </div>
              </div>

              {/* Multilingual Synonym / Alias Management */}
              <div className="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl p-5 shadow-sm space-y-3">
                <div className="flex items-center justify-between border-b border-zinc-100 dark:border-zinc-800 pb-3">
                  <h4 className="text-sm font-bold text-zinc-900 dark:text-zinc-100 flex items-center gap-2">
                    <Languages className="w-4 h-4 text-[#1769E0]" />
                    Multilingual Aliases &amp; Synonyms ({aliases.length})
                  </h4>
                </div>
                <form onSubmit={handleAddAlias} className="flex flex-col sm:flex-row gap-2">
                  <input
                    type="text"
                    value={aliasInput}
                    onChange={e => setAliasInput(e.target.value)}
                    placeholder="Add synonym (e.g., ስልክ, Bilbila, Mobile)..."
                    className="flex-1 px-3 py-2 text-xs rounded-xl border border-zinc-200 dark:border-zinc-700 bg-zinc-50 dark:bg-zinc-800"
                  />
                  <select
                    value={aliasLang}
                    onChange={e => setAliasLang(e.target.value as any)}
                    className="px-2.5 py-2 text-xs rounded-xl border border-zinc-200 dark:border-zinc-700 bg-zinc-50 dark:bg-zinc-800"
                  >
                    <option value="en">EN</option>
                    <option value="am">AM</option>
                    <option value="om">OM</option>
                    <option value="ti">TI</option>
                  </select>
                  <Button type="submit" size="sm" disabled={aliasBusy || !aliasInput.trim()}>
                    <Plus className="w-3.5 h-3.5 mr-1" /> Add
                  </Button>
                </form>
                <div className="flex flex-wrap gap-1.5">
                  {aliases.map(a => (
                    <span
                      key={a.id}
                      className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-xl bg-zinc-100 dark:bg-zinc-800 text-xs text-zinc-800 dark:text-zinc-200 border border-zinc-200 dark:border-zinc-700"
                    >
                      <span className="text-[10px] font-mono uppercase text-zinc-400">{a.language}</span>
                      <span>{a.alias}</span>
                      <button
                        type="button"
                        onClick={() => handleDeleteAlias(a.id)}
                        disabled={aliasBusy}
                        className="text-zinc-400 hover:text-red-500 cursor-pointer"
                        title="Remove alias"
                      >
                        <Trash2 className="w-3 h-3" />
                      </button>
                    </span>
                  ))}
                  {aliases.length === 0 && (
                    <span className="text-xs text-zinc-400">No aliases registered yet for this category.</span>
                  )}
                </div>
              </div>

              {/* Effective Inherited Attributes */}
              <div className="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl p-5 shadow-sm space-y-3">
                <div className="flex items-center justify-between border-b border-zinc-100 dark:border-zinc-800 pb-3">
                  <h4 className="text-sm font-bold text-zinc-900 dark:text-zinc-100 flex items-center gap-2">
                    <Sliders className="w-4 h-4 text-orange-500" />
                    Effective Inherited Attributes
                  </h4>
                  <span className="text-xs text-zinc-400">
                    {effectiveAttributes.length} Rules Active
                  </span>
                </div>

                {attrLoading ? (
                  <div className="py-6 flex justify-center">
                    <Spinner size={20} />
                  </div>
                ) : effectiveAttributes.length === 0 ? (
                  <p className="text-xs text-zinc-400 py-3">
                    No attribute inheritance rules defined for this branch.
                  </p>
                ) : (
                  <div className="space-y-2">
                    {effectiveAttributes.map((attr, idx) => (
                      <div
                        key={idx}
                        className="flex items-center justify-between p-2.5 rounded-xl border border-zinc-100 dark:border-zinc-800 bg-zinc-50/50 dark:bg-zinc-800/30 text-xs"
                      >
                        <div>
                          <span className="font-bold text-zinc-800 dark:text-zinc-200 block">
                            {attr.name_en || attr.slug}
                          </span>
                          <span className="text-[11px] text-zinc-400 font-mono">
                            Type: {attr.data_type} {attr.unit ? `(${attr.unit})` : ''}
                          </span>
                        </div>
                        <div className="flex items-center gap-1.5">
                          {attr.is_required && (
                            <span className="text-[10px] px-1.5 py-0.5 rounded bg-red-100 dark:bg-red-900/30 text-red-600 dark:text-red-400 font-bold">
                              Required
                            </span>
                          )}
                          {attr.is_inherited && (
                            <span className="text-[10px] px-1.5 py-0.5 rounded bg-blue-100 dark:bg-blue-900/30 text-blue-600 dark:text-blue-400 font-bold">
                              Inherited
                            </span>
                          )}
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </div>

              {/* Cross-Sector Relationships */}
              <div className="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl p-5 shadow-sm space-y-3">
                <div className="flex items-center justify-between border-b border-zinc-100 dark:border-zinc-800 pb-3">
                  <h4 className="text-sm font-bold text-zinc-900 dark:text-zinc-100 flex items-center gap-2">
                    <Tag className="w-4 h-4 text-orange-500" />
                    Cross-Sector Graph Relationships
                  </h4>
                  <span className="text-xs text-zinc-400">
                    {relationships.length} Links
                  </span>
                </div>

                {relationships.length === 0 ? (
                  <p className="text-xs text-zinc-400 py-3">
                    No explicit cross-domain links defined for this concept.
                  </p>
                ) : (
                  <div className="space-y-2">
                    {relationships.map((rel, idx) => (
                      <div
                        key={idx}
                        className="flex items-center justify-between p-2.5 rounded-xl border border-zinc-100 dark:border-zinc-800 bg-zinc-50/50 dark:bg-zinc-800/30 text-xs"
                      >
                        <div className="flex items-center gap-2">
                          <span className="px-2 py-0.5 rounded font-mono font-bold text-[10px] bg-orange-100 dark:bg-orange-900/30 text-orange-600 dark:text-orange-400">
                            {rel.relationship_type_code}
                          </span>
                          <ArrowRight className="w-3.5 h-3.5 text-zinc-400" />
                          <span className="font-semibold text-zinc-800 dark:text-zinc-200">
                            {rel.target_concept?.canonical_name || `Concept #${rel.target_concept_id}`}
                          </span>
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            </>
          ) : (
            <div className="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl p-12 text-center shadow-sm">
              <Info className="w-8 h-8 text-zinc-400 mx-auto mb-3" />
              <h3 className="text-sm font-bold text-zinc-700 dark:text-zinc-300">
                No Node Selected
              </h3>
              <p className="text-xs text-zinc-400 mt-1 max-w-sm mx-auto">
                Click any node in the left hierarchy tree to inspect inherited attributes, cross-sector links, and manage multilingual synonyms.
              </p>
            </div>
          )}
        </div>
      </div>

      {/* Create Concept & Placement Modal */}
      {showConceptModal && (
        <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-xs">
          <div className="bg-white dark:bg-zinc-900 border border-zinc-200 dark:border-zinc-800 rounded-2xl w-full max-w-lg p-5 space-y-4 shadow-2xl">
            <div className="flex items-center justify-between border-b border-zinc-100 dark:border-zinc-800 pb-3">
              <h3 className="font-bold text-base text-zinc-900 dark:text-white">
                Create Classification Concept &amp; Placement
              </h3>
              <button type="button" onClick={() => setShowConceptModal(false)} className="text-zinc-400 hover:text-zinc-600">
                <X className="w-4 h-4" />
              </button>
            </div>
            <form onSubmit={handleCreateConcept} className="space-y-3 text-xs">
              <div className="grid grid-cols-2 gap-2.5">
                <div>
                  <label className="font-bold text-zinc-500 block mb-1">English Name *</label>
                  <input
                    required
                    value={conceptForm.name_en}
                    onChange={e => setConceptForm(f => ({ ...f, name_en: e.target.value, canonical_name: f.canonical_name || e.target.value }))}
                    placeholder="e.g., Gaming PC"
                    className="w-full px-3 py-2 rounded-xl border border-zinc-200 dark:border-zinc-700 bg-zinc-50 dark:bg-zinc-800"
                  />
                </div>
                <div>
                  <label className="font-bold text-zinc-500 block mb-1">Amharic (አማርኛ)</label>
                  <input
                    value={conceptForm.name_am}
                    onChange={e => setConceptForm(f => ({ ...f, name_am: e.target.value }))}
                    placeholder="ጌሚንግ ፒሲ"
                    className="w-full px-3 py-2 rounded-xl border border-zinc-200 dark:border-zinc-700 bg-zinc-50 dark:bg-zinc-800"
                  />
                </div>
                <div>
                  <label className="font-bold text-zinc-500 block mb-1">Afaan Oromo</label>
                  <input
                    value={conceptForm.name_om}
                    onChange={e => setConceptForm(f => ({ ...f, name_om: e.target.value }))}
                    placeholder="Kompiitara Taphaa"
                    className="w-full px-3 py-2 rounded-xl border border-zinc-200 dark:border-zinc-700 bg-zinc-50 dark:bg-zinc-800"
                  />
                </div>
                <div>
                  <label className="font-bold text-zinc-500 block mb-1">Tigrinya (ትግርኛ)</label>
                  <input
                    value={conceptForm.name_ti}
                    onChange={e => setConceptForm(f => ({ ...f, name_ti: e.target.value }))}
                    placeholder="ኮምፒዩተር ጸወታ"
                    className="w-full px-3 py-2 rounded-xl border border-zinc-200 dark:border-zinc-700 bg-zinc-50 dark:bg-zinc-800"
                  />
                </div>
              </div>
              <div className="grid grid-cols-2 gap-2.5">
                <div>
                  <label className="font-bold text-zinc-500 block mb-1">Concept Type</label>
                  <select
                    value={conceptForm.concept_type}
                    onChange={e => setConceptForm(f => ({ ...f, concept_type: e.target.value as any }))}
                    className="w-full px-3 py-2 rounded-xl border border-zinc-200 dark:border-zinc-700 bg-zinc-50 dark:bg-zinc-800"
                  >
                    <option value="PRODUCT">PRODUCT</option>
                    <option value="SERVICE">SERVICE</option>
                    <option value="EQUIPMENT">EQUIPMENT</option>
                    <option value="PROPERTY">PROPERTY</option>
                    <option value="EMPLOYMENT">EMPLOYMENT</option>
                    <option value="MATERIAL">MATERIAL</option>
                  </select>
                </div>
                <div>
                  <label className="font-bold text-zinc-500 block mb-1">Parent Node</label>
                  <div className="px-3 py-2 rounded-xl border border-zinc-200 dark:border-zinc-700 bg-zinc-100 dark:bg-zinc-800 text-zinc-500 truncate">
                    {selectedNode ? `#${selectedNode.id} ${selectedNode.name_en || selectedNode.name}` : 'Root Level'}
                  </div>
                </div>
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <Button type="button" variant="secondary" onClick={() => setShowConceptModal(false)}>Cancel</Button>
                <Button type="submit" disabled={creatingConcept}>
                  {creatingConcept ? 'Creating...' : 'Create Concept'}
                </Button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
