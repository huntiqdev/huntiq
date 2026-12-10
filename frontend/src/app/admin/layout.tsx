'use client';
import { ReactNode, useEffect, useState, useMemo } from 'react';
import { useAuth } from '@/context/AuthContext';
import { useRouter, usePathname } from 'next/navigation';
import { Spinner } from '@/components/ui/Spinner';
import Link from 'next/link';
import {
  LayoutDashboard, Settings, Users, Package, LogOut, FileText, Activity,
  BadgeCheck, AlertTriangle, Scale, FolderTree, Tag, Search, MapPin, Image as ImageIcon,
  DollarSign, TrendingUp, Crown, ArrowUpCircle, Share2, Store, Receipt, X,
  ShieldAlert, ShieldCheck, Server, CreditCard, Headphones, ChevronDown,
  Folder, FolderOpen, ChevronsUpDown, Filter, KeyRound
} from 'lucide-react';
import { AdminHeaderTopBar } from '@/components/admin/enterprise/AdminHeaderTopBar';
import { MultiStepListingWizard } from '@/components/admin/enterprise/MultiStepListingWizard';
import { HuntiqLogo } from '@/components/ui/HuntiqLogo';

interface AdminSidebarProps {
  onClose?: () => void;
  className?: string;
}

interface NavLink {
  href: string;
  label: string;
  icon: any;
  visible: boolean;
}

interface NavGroup {
  id: string;
  title: string;
  badge?: string;
  links: NavLink[];
}

function AdminSidebar({ onClose, className = '' }: AdminSidebarProps) {
  const {
    isSuperAdmin, isPlatformOwner, isPlatformAdmin, isSecurityAdmin,
    isOperationsAdmin, isModerator, isSupportAgent,
    hasAdminPermission, logout
  } = useAuth();
  const pathname = usePathname();

  const roleLabel = isPlatformOwner ? 'Platform Owner'
    : isPlatformAdmin ? 'Platform Administrator'
    : isSecurityAdmin ? 'Security Administrator'
    : isOperationsAdmin ? 'Operations Administrator'
    : isModerator ? 'Content Moderator'
    : isSupportAgent ? 'Customer Support Agent'
    : isSuperAdmin ? 'Super Admin'
    : 'Enterprise Staff';

  const roleBadgeStyle = isPlatformOwner
    ? 'text-rose-400 border-rose-500/30 bg-rose-950/30'
    : isPlatformAdmin
    ? 'text-blue-400 border-blue-500/30 bg-blue-950/30'
    : isSecurityAdmin
    ? 'text-emerald-400 border-emerald-500/30 bg-emerald-950/30'
    : 'text-[#38A5FF] border-[#1769E0]/30 bg-[#1769E0]/15';

  const navigationGroups: NavGroup[] = useMemo(() => [
    {
      id: 'consoles',
      title: 'ENTERPRISE CONSOLES',
      badge: 'Command',
      links: [
        { href: '/executive-console', label: 'Executive Cockpit', icon: ShieldAlert, visible: isPlatformOwner || isSuperAdmin },
        { href: '/security-console', label: 'Security SOC Defense', icon: ShieldCheck, visible: isSecurityAdmin || isPlatformOwner || isSuperAdmin },
        { href: '/platform-console', label: 'Platform Infrastructure', icon: Server, visible: isPlatformAdmin || isPlatformOwner || isSuperAdmin },
        { href: '/operations-console', label: 'Operations Command', icon: Activity, visible: isOperationsAdmin || isPlatformOwner || isSuperAdmin },
        { href: '/moderation-console', label: 'Trust & Moderation', icon: BadgeCheck, visible: isModerator || isOperationsAdmin || isPlatformOwner || isSuperAdmin },
        { href: '/support-console', label: 'Customer Support', icon: Headphones, visible: isSupportAgent || isPlatformOwner || isSuperAdmin },
      ],
    },
    {
      id: 'operations',
      title: 'OPERATIONS & CONTROL',
      links: [
        { href: '/admin/dashboard', label: 'Overview', icon: LayoutDashboard, visible: true },
        { href: '/admin/approvals', label: 'OTP & Payment Approvals', icon: KeyRound, visible: true },
        { href: '/admin/sellers', label: 'Sellers & Landlords', icon: Store, visible: isPlatformOwner || isPlatformAdmin || isOperationsAdmin || hasAdminPermission('sellers') },
        { href: '/admin/operations', label: 'Operations Monitor', icon: Activity, visible: isPlatformOwner || isPlatformAdmin || isSecurityAdmin || isOperationsAdmin || hasAdminPermission('operations') },
      ],
    },
    {
      id: 'catalog',
      title: 'LISTINGS & CATALOG',
      links: [
        { href: '/admin/products',  label: 'Products & Rentals', icon: Package,   visible: isPlatformOwner || isPlatformAdmin || isOperationsAdmin || isModerator || hasAdminPermission('pending') || hasAdminPermission('products') },
        { href: '/admin/classification', label: 'Universal Classification', icon: FolderTree, visible: isPlatformOwner || isPlatformAdmin || isOperationsAdmin || hasAdminPermission('categories') },
        { href: '/admin/categories',label: 'Legacy Categories', icon: FolderTree, visible: isPlatformOwner || isPlatformAdmin || isOperationsAdmin || hasAdminPermission('categories') },
        { href: '/admin/attributes', label: 'Attributes',         icon: Tag,        visible: isPlatformOwner || isPlatformAdmin || isOperationsAdmin || hasAdminPermission('categories') },
        { href: '/admin/locations', label: 'Locations & GPS',     icon: MapPin,     visible: isPlatformOwner || isPlatformAdmin || isOperationsAdmin || hasAdminPermission('locations') || hasAdminPermission('categories') },
        { href: '/admin/search',    label: 'Search Analytics',    icon: Search,     visible: isPlatformOwner || isPlatformAdmin || isOperationsAdmin || hasAdminPermission('analytics') },
        { href: '/admin/banners',  label: 'Hero Banners',        icon: ImageIcon,  visible: isPlatformOwner || isPlatformAdmin || hasAdminPermission('banners') },
      ],
    },
    {
      id: 'monetization',
      title: 'MEMBERSHIPS & MONETIZATION',
      links: [
        { href: '/admin/upgrades', label: 'Tier Upgrades', icon: ArrowUpCircle, visible: isPlatformOwner || isPlatformAdmin || isOperationsAdmin || hasAdminPermission('seller_upgrades') || hasAdminPermission('buyer_upgrades') },
        { href: '/admin/premium-users', label: 'Premium Subscribers', icon: Crown, visible: isPlatformOwner || isPlatformAdmin || hasAdminPermission('premium_users') },
        { href: '/admin/referrals', label: 'Referral Payouts', icon: Share2, visible: isPlatformOwner || isPlatformAdmin || hasAdminPermission('referrals') },
      ],
    },
    {
      id: 'finance',
      title: 'FINANCE & PLANNING',
      links: [
        { href: '/admin/payments', label: 'Payment Gateway Governance', icon: CreditCard, visible: isPlatformOwner || isPlatformAdmin || hasAdminPermission('finance') || hasAdminPermission('transactions') },
        { href: '/admin/transactions', label: 'Transactions Ledger', icon: Receipt, visible: isPlatformOwner || isPlatformAdmin || isOperationsAdmin || hasAdminPermission('transactions') },
        { href: '/admin/finance', label: 'Financial Planning & FP&A', icon: TrendingUp, visible: isPlatformOwner || isPlatformAdmin || hasAdminPermission('profit') || hasAdminPermission('finance') },
        { href: '/admin/profit', label: 'Historical Profit Analytics', icon: DollarSign, visible: isPlatformOwner || isPlatformAdmin || hasAdminPermission('profit') },
      ],
    },
    {
      id: 'governance',
      title: 'GOVERNANCE & SYSTEM',
      links: [
        { href: '/admin/users', label: 'Admin Accounts & Roles', icon: Users, visible: isPlatformOwner || isSuperAdmin || isSecurityAdmin || isOperationsAdmin || isPlatformAdmin },
        { href: '/admin/settings', label: 'Platform Settings', icon: Settings, visible: isPlatformOwner || isPlatformAdmin || hasAdminPermission('settings') },
        { href: '/admin/logs', label: 'Security & Audit Logs', icon: FileText, visible: isPlatformOwner || isSecurityAdmin || hasAdminPermission('logs') },
      ],
    },
    {
      id: 'trust',
      title: 'TRUST & COMPLIANCE',
      links: [
        { href: '/admin/verification', label: 'Provider Verification', icon: BadgeCheck, visible: isPlatformOwner || isPlatformAdmin || isOperationsAdmin || hasAdminPermission('seller_verification') },
        { href: '/admin/trust-safety', label: 'Trust & Safety', icon: AlertTriangle, visible: isPlatformOwner || isPlatformAdmin || isSecurityAdmin || isOperationsAdmin || isModerator || hasAdminPermission('trust_safety') },
        { href: '/admin/refunds', label: 'Refund Requests', icon: FileText, visible: isPlatformOwner || isPlatformAdmin || isOperationsAdmin || hasAdminPermission('refunds') },
        { href: '/admin/appeals', label: 'Account Appeals', icon: Scale, visible: isPlatformOwner || isPlatformAdmin || isOperationsAdmin || hasAdminPermission('appeals') },
      ],
    },
  ], [isPlatformOwner, isSuperAdmin, isPlatformAdmin, isSecurityAdmin, isOperationsAdmin, isModerator, isSupportAgent, hasAdminPermission]);

  // Determine active group based on current URL path
  const activeGroupId = useMemo(() => {
    for (const group of navigationGroups) {
      for (const link of group.links) {
        if (!link.visible) continue;
        if (pathname === link.href) return group.id;
        if (link.href !== '/admin/dashboard' && pathname.startsWith(link.href)) {
          return group.id;
        }
      }
    }
    return 'operations';
  }, [pathname, navigationGroups]);

  // Folder open/closed states — defaults to only the active group open ("like cloth and open like folder structur")
  const [openFolders, setOpenFolders] = useState<Record<string, boolean>>(() => ({
    [activeGroupId]: true,
  }));

  const [searchTerm, setSearchTerm] = useState('');

  // Keep folder containing active link open when pathname changes
  useEffect(() => {
    if (activeGroupId) {
      setOpenFolders((prev) => ({
        ...prev,
        [activeGroupId]: true,
      }));
    }
  }, [activeGroupId]);

  const toggleFolder = (groupId: string) => {
    setOpenFolders((prev) => ({
      ...prev,
      [groupId]: !prev[groupId],
    }));
  };

  const expandAll = () => {
    const all: Record<string, boolean> = {};
    navigationGroups.forEach((g) => { all[g.id] = true; });
    setOpenFolders(all);
  };

  const collapseAll = () => {
    const none: Record<string, boolean> = {};
    navigationGroups.forEach((g) => { none[g.id] = false; });
    setOpenFolders(none);
  };

  // Filter groups and links if user types a search query
  const filteredGroups = useMemo(() => {
    if (!searchTerm.trim()) {
      return navigationGroups.map(g => ({
        ...g,
        visibleLinks: g.links.filter(l => l.visible)
      })).filter(g => g.visibleLinks.length > 0);
    }
    const q = searchTerm.toLowerCase();
    return navigationGroups.map(g => {
      const groupMatch = g.title.toLowerCase().includes(q);
      const matchedLinks = g.links.filter(l => l.visible && (groupMatch || l.label.toLowerCase().includes(q)));
      return {
        ...g,
        visibleLinks: matchedLinks
      };
    }).filter(g => g.visibleLinks.length > 0);
  }, [navigationGroups, searchTerm]);

  return (
    <aside className={`adm-sidebar w-72 text-slate-300 min-h-screen flex flex-col shrink-0 border-r ${className}`}>
      {/* Header Branding */}
      <div className="p-4 sm:p-5 flex items-center justify-between border-b border-slate-800/80">
        <div className="flex items-center gap-3">
          <HuntiqLogo size="sm" href="/admin/dashboard" />
          <div>
            <h2 className="text-sm font-black text-white leading-none">HUNTIQ Admin</h2>
            <span className={`inline-block text-[9px] font-black uppercase tracking-wider mt-1 px-2 py-0.5 rounded-md border ${roleBadgeStyle}`}>
              {roleLabel}
            </span>
          </div>
        </div>
        {onClose && (
          <button
            onClick={onClose}
            className="lg:hidden p-1.5 rounded-xl text-slate-400 hover:text-white hover:bg-slate-800 transition-colors"
            aria-label="Close menu"
          >
            <X size={18} />
          </button>
        )}
      </div>

      {/* Quick Search & Folder Accordion Controls */}
      <div className="px-3 pt-3 pb-2 border-b border-slate-800/60 space-y-2">
        <div className="relative">
          <Search size={13} className="absolute left-2.5 top-2.5 text-slate-500" />
          <input
            type="text"
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
            placeholder="Filter consoles & modules..."
            className="w-full pl-8 pr-2.5 py-1.5 bg-slate-900/90 border border-slate-800/90 rounded-lg text-xs text-white placeholder-slate-500 focus:outline-none focus:border-[#1769E0] transition-colors"
          />
          {searchTerm && (
            <button
              onClick={() => setSearchTerm('')}
              className="absolute right-2.5 top-2.5 text-slate-500 hover:text-slate-300"
            >
              <X size={12} />
            </button>
          )}
        </div>

        <div className="flex items-center justify-between px-1 text-[10px] text-slate-500 font-bold uppercase tracking-wider">
          <span className="flex items-center gap-1">
            <FolderTree size={11} className="text-slate-400" /> Folder Navigation
          </span>
          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={expandAll}
              className="text-slate-400 hover:text-white hover:underline transition-colors"
              title="Expand All Folders"
            >
              Expand
            </button>
            <span>•</span>
            <button
              type="button"
              onClick={collapseAll}
              className="text-slate-400 hover:text-white hover:underline transition-colors"
              title="Collapse All Folders"
            >
              Fold
            </button>
          </div>
        </div>
      </div>
      
      {/* Collapsible Folder Navigation */}
      <nav className="flex-1 p-2.5 space-y-1.5 overflow-y-auto admin-scrollbar">
        {filteredGroups.map((group) => {
          const isOpen = searchTerm.trim().length > 0 || !!openFolders[group.id];
          const hasActiveLink = group.visibleLinks.some((l) => 
            pathname === l.href || (l.href !== '/admin/dashboard' && pathname.startsWith(l.href))
          );

          return (
            <div
              key={group.id}
              className={`rounded-xl border transition-all duration-200 ${
                hasActiveLink
                  ? 'bg-slate-900/40 border-slate-800/90 shadow-sm'
                  : 'bg-transparent border-transparent hover:border-slate-800/50'
              }`}
            >
              {/* Folder Header Button ("act as button like folder structur") */}
              <button
                type="button"
                onClick={() => toggleFolder(group.id)}
                className={`w-full flex items-center justify-between px-2.5 py-2 rounded-xl text-left transition-colors group ${
                  hasActiveLink
                    ? 'text-white'
                    : 'text-slate-400 hover:text-white hover:bg-slate-900/60'
                }`}
                aria-expanded={isOpen}
              >
                <div className="flex items-center gap-2 min-w-0">
                  {isOpen ? (
                    <FolderOpen size={15} className={hasActiveLink ? 'text-[#38A5FF] shrink-0' : 'text-slate-400 group-hover:text-white shrink-0'} />
                  ) : (
                    <Folder size={15} className={hasActiveLink ? 'text-[#38A5FF] shrink-0' : 'text-slate-500 group-hover:text-slate-300 shrink-0'} />
                  )}
                  <span className="text-[11px] font-extrabold tracking-wide uppercase truncate">
                    {group.title}
                  </span>
                </div>

                <div className="flex items-center gap-1.5 shrink-0 ml-1">
                  <span className={`text-[10px] font-mono px-1.5 py-0.2 rounded-md ${
                    hasActiveLink
                      ? 'bg-[#1769E0]/20 text-[#38A5FF] border border-[#1769E0]/30 font-bold'
                      : 'bg-slate-800/60 text-slate-500 font-semibold'
                  }`}>
                    {group.visibleLinks.length}
                  </span>
                  <ChevronDown
                    size={13}
                    className={`text-slate-500 transition-transform duration-200 ${
                      isOpen ? 'rotate-180 text-slate-300' : ''
                    }`}
                  />
                </div>
              </button>

              {/* Collapsible Drop List ("like cloth and open") */}
              {isOpen && (
                <div className="pl-3 pr-1 py-1 space-y-0.5 border-l-2 border-slate-800/80 ml-4 my-1 animate-fadeIn">
                  {group.visibleLinks.map((link) => {
                    const active = pathname === link.href || (link.href !== '/admin/dashboard' && pathname.startsWith(link.href));
                    return (
                      <Link
                        key={link.href}
                        href={link.href}
                        onClick={onClose}
                        className={`flex items-center gap-2.5 px-2.5 py-1.5 rounded-lg text-xs font-semibold transition-all ${
                          active
                            ? 'bg-[#1769E0]/20 text-[#38A5FF] border border-[#1769E0]/30 shadow-sm font-bold'
                            : 'text-slate-400 hover:bg-slate-900/90 hover:text-white'
                        }`}
                      >
                        <link.icon size={13} className={active ? 'text-[#38A5FF] shrink-0' : 'text-slate-500 shrink-0'} />
                        <span className="truncate">{link.label}</span>
                      </Link>
                    );
                  })}
                </div>
              )}
            </div>
          );
        })}
      </nav>

      {/* Footer Sign Out */}
      <div className="p-3 border-t border-slate-800/80">
        <button
          onClick={logout}
          className="flex items-center gap-2.5 px-3 py-2 w-full rounded-xl text-xs font-bold text-rose-400 hover:bg-rose-500/10 transition-all border border-rose-500/20"
        >
          <LogOut size={14} /> Sign Out Enterprise
        </button>
      </div>
    </aside>
  );
}

export default function AdminLayout({ children }: { children: ReactNode }) {
  const { user, loading, isAdmin } = useAuth();
  const router = useRouter();
  const pathname = usePathname();
  const [selectedBranch, setSelectedBranch] = useState('all');
  const [isWizardOpen, setIsWizardOpen] = useState(false);
  const [isMobileSidebarOpen, setIsMobileSidebarOpen] = useState(false);

  // Check if current page is any administrative portal login entrypoint
  const isLoginPage =
    pathname === '/admin/login' ||
    pathname.startsWith('/admin/owner-login') ||
    pathname.startsWith('/admin/platform-login') ||
    pathname.startsWith('/admin/security-login') ||
    pathname.startsWith('/admin/staff-login') ||
    pathname.startsWith('/admin/ceo-login');

  useEffect(() => {
    if (!loading && (!user || !isAdmin) && !isLoginPage) {
      router.push(`/staff/login?redirect=${encodeURIComponent(pathname)}`);
    }
  }, [user, loading, isAdmin, isLoginPage, pathname, router]);

  if (loading) return <div className="adm-shell h-screen flex items-center justify-center"><Spinner /></div>;

  // Login pages render without the authenticated sidebar
  if (isLoginPage) {
    return <div className="adm-shell min-h-screen">{children}</div>;
  }

  // Must be logged in as admin for all other routes
  if (!user || !isAdmin) return null;

  return (
    <div className="adm-shell flex min-h-screen font-sans selection:bg-[#2563EB] selection:text-white">
      {/* Desktop Persistent Sidebar */}
      <AdminSidebar className="hidden lg:flex" />

      {/* Mobile Drawer Sidebar */}
      {isMobileSidebarOpen && (
        <div className="fixed inset-0 z-50 lg:hidden flex animate-fade-in">
          <div
            className="fixed inset-0 bg-slate-950/70 backdrop-blur-sm"
            onClick={() => setIsMobileSidebarOpen(false)}
            aria-hidden="true"
          />
          <div className="relative z-10 w-72 h-full shadow-2xl animate-slide-in-left">
            <AdminSidebar onClose={() => setIsMobileSidebarOpen(false)} />
          </div>
        </div>
      )}

      <main className="adm-main flex-1 min-w-0 flex flex-col h-screen overflow-y-auto admin-scrollbar">
        <AdminHeaderTopBar
          onOpenWizard={() => setIsWizardOpen(true)}
          selectedBranch={selectedBranch}
          onBranchChange={setSelectedBranch}
          onToggleMobileSidebar={() => setIsMobileSidebarOpen((prev) => !prev)}
        />
        <div className="flex-1 p-3.5 sm:p-6 lg:p-8 space-y-6">
          {children}
        </div>
      </main>

      {/* Global Form Wizard */}
      <MultiStepListingWizard
        isOpen={isWizardOpen}
        onClose={() => setIsWizardOpen(false)}
        onSuccess={() => setIsWizardOpen(false)}
      />
    </div>
  );
}
