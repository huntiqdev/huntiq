'use client';
import { useRef, useState, useCallback, useEffect } from 'react';
import Link from 'next/link';
import {
  X,
  Upload,
  AlertCircle,
  Loader2,
  ImageOff,
  Globe,
  Sparkles,
  Lock,
  Trash2,
  Plus,
  Crop,
  Check,
  Eye,
} from 'lucide-react';
import { useLocale } from '@/hooks/useLocale';
import { useAuth } from '@/context/AuthContext';
import { usePaymentSettings } from '@/hooks/usePaymentSettings';
import { api } from '@/lib/api';
import { resolveImageUrl } from '@/lib/utils/imageUrl';
import { ImageCropperModal } from '@/components/ui/ImageCropperModal';
import { fmtTpl } from '@/lib/i18n';

const MAX_FILE_SIZE = 10 * 1024 * 1024; // Up to 10 MB per image
const ACCEPTED_MIME = ['image/jpeg', 'image/png', 'image/webp'];
const ACCEPTED_ATTR = 'image/jpeg,image/png,image/webp';

function BrokenImage({ index }: { index: number }) {
  return (
    <div className="w-full h-full flex flex-col items-center justify-center gap-1 bg-zinc-100 dark:bg-zinc-800 text-zinc-400 dark:text-zinc-600">
      <ImageOff size={18} />
      <span className="text-[9px]">#{index + 1}</span>
    </div>
  );
}

interface Props {
  urls: string[];
  onChange: (urls: string[]) => void;
  maxImages?: number;
}

export function ImageUploader({ urls, onChange, maxImages = 20 }: Props) {
  const { t } = useLocale();
  const { user } = useAuth();
  const inputRef = useRef<HTMLInputElement>(null);
  const cropInputRef = useRef<HTMLInputElement>(null);

  const [activeTab, setActiveTab] = useState<'upload' | 'url'>('upload');
  const [urlInput, setUrlInput] = useState('');
  const [urlImporting, setUrlImporting] = useState(false);
  const [uploading, setUploading] = useState(false);
  const [error, setError] = useState('');
  const [brokenIndexes, setBrokenIndexes] = useState<Set<number>>(new Set());

  // Cropper states
  const [pendingCropFile, setPendingCropFile] = useState<File | null>(null);
  const [replaceIndex, setReplaceIndex] = useState<number | null>(null);
  const [cropBeforeUpload, setCropBeforeUpload] = useState(false);

  // 2-second press delete state
  const [pressingIndex, setPressingIndex] = useState<number | null>(null);
  const [pressProgress, setPressProgress] = useState(0);
  const pressTimerRef = useRef<NodeJS.Timeout | null>(null);
  const progressIntervalRef = useRef<NodeJS.Timeout | null>(null);

  const isPrivileged =
    user?.role === 'admin' ||
    user?.tier === 'gold' ||
    user?.tier === 'premium' ||
    user?.buyerTier === 'gold' ||
    user?.buyerTier === 'premium';

  const { settings } = usePaymentSettings();
  const tierDict = (t as any).tier ?? {};
  const u = (t as any).ui ?? {};
  const tierMaxImages =
    user?.role === 'admin' || user?.tier === 'premium' || user?.buyerTier === 'premium'
      ? Math.max(maxImages, settings.premium_max_images)
      : user?.tier === 'gold' || user?.buyerTier === 'gold'
      ? Math.min(maxImages, settings.gold_max_images)
      : settings.normal_max_images;
  const effectiveMaxImages = tierMaxImages || maxImages;

  const markBroken = useCallback((i: number) => {
    setBrokenIndexes(prev => new Set(prev).add(i));
  }, []);

  const remove = useCallback((i: number) => {
    onChange(urls.filter((_, idx) => idx !== i));
    setBrokenIndexes(prev => {
      const next = new Set<number>();
      prev.forEach(idx => { if (idx !== i) next.add(idx > i ? idx - 1 : idx); });
      return next;
    });
  }, [urls, onChange]);

  // Handle 2-second hold to delete
  const startPress = (i: number) => {
    setPressingIndex(i);
    setPressProgress(0);

    const startTime = Date.now();
    const duration = 2000; // 2 seconds

    progressIntervalRef.current = setInterval(() => {
      const elapsed = Date.now() - startTime;
      const progress = Math.min(100, (elapsed / duration) * 100);
      setPressProgress(progress);
    }, 50);

    pressTimerRef.current = setTimeout(() => {
      cancelPress();
      remove(i);
    }, duration);
  };

  const cancelPress = () => {
    if (pressTimerRef.current) clearTimeout(pressTimerRef.current);
    if (progressIntervalRef.current) clearInterval(progressIntervalRef.current);
    setPressingIndex(null);
    setPressProgress(0);
  };

  useEffect(() => {
    return () => {
      if (pressTimerRef.current) clearTimeout(pressTimerRef.current);
      if (progressIntervalRef.current) clearInterval(progressIntervalRef.current);
    };
  }, []);

  const uploadSingleFile = async (f: File, targetIndex?: number) => {
    if (!user?.token) return;
    setUploading(true);
    setError('');
    try {
      const url = await api.uploadImage(f, user.token);
      if (!url || typeof url !== 'string' || url.trim() === '') {
        throw new Error('Upload failed');
      }
      if (typeof targetIndex === 'number' && targetIndex >= 0 && targetIndex < urls.length) {
        // Replace existing photo with newly cropped photo
        const updated = [...urls];
        updated[targetIndex] = url;
        onChange(updated);
      } else {
        onChange([...urls, url]);
      }
    } catch (e: any) {
      setError(e.message ?? 'Upload failed');
    } finally {
      setUploading(false);
      setReplaceIndex(null);
    }
  };

  const handleFiles = async (files: FileList | null) => {
    if (!files || files.length === 0) return;
    if (!user?.token) { setError('Not authenticated'); return; }

    const remaining = effectiveMaxImages - urls.length;
    if (remaining <= 0) {
      setError(`Maximum ${effectiveMaxImages} images allowed for this account.`);
      return;
    }
    const toUpload = Array.from(files).slice(0, remaining);

    for (const f of toUpload) {
      if (f.size > MAX_FILE_SIZE) {
        const sz = (f.size / (1024 * 1024)).toFixed(1);
        setPendingCropFile(f);
        setReplaceIndex(null);
        setError(`"${f.name}" is ${sz} MB (max 10 MB). Adjust in crop tool to fit.`);
        return;
      }
      if (!ACCEPTED_MIME.includes(f.type)) {
        setError(`"${f.name}" is not a valid JPEG, PNG, or WebP image`);
        return;
      }
      if (f.size === 0) {
        setError(`"${f.name}" is empty`);
        return;
      }
    }

    // If "Crop Before Upload" is checked, crop the first selected file interactively
    if (cropBeforeUpload && toUpload.length > 0) {
      setPendingCropFile(toUpload[0]);
      setReplaceIndex(null);
      if (inputRef.current) inputRef.current.value = '';
      return;
    }

    setError('');
    setUploading(true);
    try {
      const uploaded: string[] = [];
      for (const f of toUpload) {
        const url = await api.uploadImage(f, user.token);
        if (!url || typeof url !== 'string' || url.trim() === '') {
          throw new Error('Server returned an empty URL — upload may have failed');
        }
        uploaded.push(url);
      }
      onChange([...urls, ...uploaded]);
    } catch (e: any) {
      setError(e.message ?? 'Upload failed');
    } finally {
      setUploading(false);
      if (inputRef.current) inputRef.current.value = '';
    }
  };

  // Convert an existing image URL back to a File for in-place re-cropping
  const handleCropExistingImage = async (url: string, index: number) => {
    try {
      setUploading(true);
      const res = await fetch(url);
      const blob = await res.blob();
      const file = new File([blob], `photo_${index + 1}.jpg`, { type: blob.type || 'image/jpeg' });
      setPendingCropFile(file);
      setReplaceIndex(index);
    } catch (e) {
      // Fallback: trigger file picker to choose fresh image to crop
      setReplaceIndex(index);
      cropInputRef.current?.click();
    } finally {
      setUploading(false);
    }
  };

  const handleUrlImport = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!user?.token) {
      setError('Not authenticated');
      return;
    }
    const cleanUrl = urlInput.trim();
    if (!cleanUrl) return;

    if (!isPrivileged) {
      setError('Importing from URL is exclusively for Gold and Premium members');
      return;
    }

    if (urls.length >= effectiveMaxImages) {
      setError(`Maximum ${effectiveMaxImages} images reached`);
      return;
    }

    setUrlImporting(true);
    setError('');
    try {
      const uploadedUrl = await api.importImageFromURL(cleanUrl, user.token);
      if (!uploadedUrl) throw new Error('Failed to import image');
      onChange([...urls, uploadedUrl]);
      setUrlInput('');
    } catch (e: any) {
      setError(e.message ?? 'Failed to import image from URL');
    } finally {
      setUrlImporting(false);
    }
  };

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    handleFiles(e.dataTransfer.files);
  };

  const canAdd = urls.length < effectiveMaxImages && !uploading && !urlImporting;

  return (
    <div className="space-y-3">
      {/* Header bar */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
        <label className="text-xs font-bold text-zinc-700 dark:text-zinc-300 flex items-center gap-1.5">
          <span>{t.ui.upload_image ?? 'Images'}</span>
          <span className="text-[11px] font-normal text-zinc-400">
            ({urls.length}/{effectiveMaxImages} photos)
          </span>
        </label>

        <div className="flex items-center gap-2">
          {/* Crop Before Upload Switch */}
          <button
            type="button"
            onClick={() => setCropBeforeUpload(!cropBeforeUpload)}
            className={`px-2.5 py-1 rounded-lg text-xs font-semibold flex items-center gap-1.5 transition-colors border ${
              cropBeforeUpload
                ? 'bg-[#1769E0]/15 text-[#1769E0] border-[#1769E0]/30 font-bold'
                : 'bg-zinc-100 dark:bg-zinc-800 text-zinc-500 border-zinc-200 dark:border-zinc-700'
            }`}
            title="When active, opens the crop tool before uploading any new image"
          >
            <Crop size={12} />
            <span>Crop Mode: {cropBeforeUpload ? 'ON' : 'OFF'}</span>
          </button>

          {/* Tab switcher: Upload vs URL Import */}
          <div className="flex items-center gap-1 bg-zinc-100 dark:bg-zinc-800 p-0.5 rounded-lg text-xs font-semibold">
            <button
              type="button"
              onClick={() => setActiveTab('upload')}
              className={`px-2.5 py-1 rounded-md transition-all ${
                activeTab === 'upload'
                  ? 'bg-white dark:bg-zinc-700 text-zinc-900 dark:text-white shadow-xs font-bold'
                  : 'text-zinc-500 hover:text-zinc-800 dark:hover:text-zinc-200'
              }`}
            >
              Upload
            </button>
            <button
              type="button"
              onClick={() => setActiveTab('url')}
              className={`px-2.5 py-1 rounded-md inline-flex items-center gap-1 transition-all ${
                activeTab === 'url'
                  ? 'bg-white dark:bg-zinc-700 text-zinc-900 dark:text-white shadow-xs font-bold'
                  : 'text-zinc-500 hover:text-zinc-800 dark:hover:text-zinc-200'
              }`}
            >
              <Globe size={11} />
              URL
              {!isPrivileged && <Lock size={10} className="text-amber-500" />}
            </button>
          </div>
        </div>
      </div>

      {/* Grid of Uploaded Images */}
      {urls.length > 0 && (
        <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-3">
          {urls.map((url, i) => {
            const isBeingPressed = pressingIndex === i;
            return (
              <div
                key={`${url}-${i}`}
                className="relative group aspect-square rounded-2xl overflow-hidden border border-zinc-200 dark:border-zinc-800 bg-zinc-100 dark:bg-zinc-900 select-none shadow-sm"
              >
                {brokenIndexes.has(i) ? (
                  <BrokenImage index={i} />
                ) : (
                  // Native img tag with high-definition rendering and auto-resolved URL
                  // eslint-disable-next-line @next/next/no-img-element
                  <img
                    src={resolveImageUrl(url)}
                    alt={`Product image ${i + 1}`}
                    className="w-full h-full object-cover transition-transform group-hover:scale-105 duration-200"
                    onError={() => markBroken(i)}
                    loading="eager"
                  />
                )}

                {/* 2-Second Hold Delete Overlay */}
                {isBeingPressed && (
                  <div className="absolute inset-0 bg-red-950/80 backdrop-blur-xs flex flex-col items-center justify-center gap-1 z-20 text-white animate-in fade-in">
                    <Trash2 className="w-6 h-6 text-red-400 animate-pulse" />
                    <span className="text-[10px] font-bold tracking-wider uppercase text-red-200">
                      Hold to Delete
                    </span>
                    <div className="w-3/4 h-1.5 bg-red-900/60 rounded-full overflow-hidden mt-1">
                      <div
                        className="h-full bg-red-500 transition-all duration-75"
                        style={{ width: `${pressProgress}%` }}
                      />
                    </div>
                  </div>
                )}

                {/* Crop & Edit Button */}
                <button
                  type="button"
                  onClick={() => handleCropExistingImage(url, i)}
                  className="absolute bottom-2 right-2 px-2 py-1 bg-zinc-900/80 hover:bg-zinc-900 text-white rounded-lg flex items-center gap-1 text-[11px] font-semibold opacity-90 group-hover:opacity-100 transition-opacity shadow-md backdrop-blur-xs z-10"
                  title="Crop and adjust photo"
                >
                  <Crop size={12} className="text-[#38A5FF]" />
                  <span>Crop</span>
                </button>

                {/* Delete Button (Click to delete or hold 2 seconds) */}
                <button
                  type="button"
                  onClick={() => remove(i)}
                  onMouseDown={() => startPress(i)}
                  onMouseUp={cancelPress}
                  onMouseLeave={cancelPress}
                  onTouchStart={() => startPress(i)}
                  onTouchEnd={cancelPress}
                  className="absolute top-2 right-2 px-2 py-1 bg-red-600/90 hover:bg-red-600 text-white rounded-lg flex items-center gap-1 text-[11px] font-semibold opacity-90 group-hover:opacity-100 transition-opacity shadow-lg backdrop-blur-xs z-10"
                  title="Click to remove or hold 2 seconds"
                >
                  <Trash2 size={12} />
                  <span>Delete</span>
                </button>

                <div className="absolute top-2 left-2 bg-black/60 backdrop-blur-xs text-white text-[10px] font-mono px-2 py-0.5 rounded-md z-10">
                  #{i + 1}
                </div>
              </div>
            );
          })}

          {/* Add Photo slot inside the grid (Only if below limit: 1 photo -> 2nd photo allowed) */}
          {canAdd && activeTab === 'upload' && (
            <button
              type="button"
              onClick={() => inputRef.current?.click()}
              className="aspect-square rounded-2xl border-2 border-dashed border-zinc-300 dark:border-zinc-700 hover:border-[#1769E0] dark:hover:border-[#1769E0] bg-zinc-50/50 dark:bg-zinc-900/40 hover:bg-[#1769E0]/5 transition-all flex flex-col items-center justify-center gap-1.5 text-zinc-500 hover:text-[#1769E0] group cursor-pointer"
            >
              <div className="w-9 h-9 rounded-full bg-zinc-200 dark:bg-zinc-800 group-hover:bg-[#1769E0] group-hover:text-white flex items-center justify-center transition-colors">
                <Plus size={18} />
              </div>
              <span className="text-xs font-bold">Add Photo</span>
            </button>
          )}
        </div>
      )}

      {/* Main Upload Dropzone (When 0 images uploaded) */}
      {urls.length === 0 && canAdd && activeTab === 'upload' && (
        <div
          onDrop={handleDrop}
          onDragOver={e => e.preventDefault()}
          onClick={() => inputRef.current?.click()}
          className="flex flex-col items-center justify-center gap-3 border-2 border-dashed border-zinc-300 dark:border-zinc-700 rounded-2xl p-8 cursor-pointer hover:border-[#1769E0] hover:bg-[#1769E0]/5 transition-all text-center"
        >
          {uploading ? (
            <>
              <Loader2 size={24} className="text-[#1769E0] animate-spin" />
              <p className="text-xs font-semibold text-zinc-600 dark:text-zinc-300">Processing photo…</p>
            </>
          ) : (
            <>
              <div className="w-12 h-12 rounded-2xl bg-[#1769E0]/10 text-[#1769E0] flex items-center justify-center">
                <Upload size={22} />
              </div>
              <div>
                <p className="text-sm font-bold text-zinc-800 dark:text-zinc-200">
                  Click or drag photos here
                </p>
                <p className="text-xs text-zinc-400 dark:text-zinc-500 mt-0.5">
                  Supports JPG, PNG, and WebP (up to 10 MB per photo)
                </p>
              </div>
              <div className="inline-flex items-center gap-1.5 text-xs text-[#1769E0] bg-[#1769E0]/10 px-3 py-1.5 rounded-xl font-medium mt-1">
                <Crop size={13} />
                <span>Crop and zoom tools included</span>
              </div>
            </>
          )}
        </div>
      )}

      {/* URL Import Tab */}
      {canAdd && activeTab === 'url' && (
        <div className="border border-zinc-200 dark:border-zinc-800 rounded-xl p-4 bg-zinc-50/60 dark:bg-zinc-900/60 space-y-3">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-1.5 text-xs font-bold text-zinc-800 dark:text-zinc-200">
              <Globe size={14} className="text-[#1769E0]" />
              Import Image from External Web URL
            </div>
            <span className="inline-flex items-center gap-1 text-[10px] font-semibold text-amber-600 bg-amber-500/10 px-2 py-0.5 rounded-full border border-amber-500/20">
              <Sparkles size={10} /> {u.gold_premium_feature_badge ?? 'Gold & Premium Feature'}
            </span>
          </div>

          {!isPrivileged ? (
            <div className="p-3 bg-amber-50 dark:bg-amber-950/30 border border-amber-200 dark:border-amber-900/40 rounded-lg text-xs text-amber-800 dark:text-amber-300 space-y-1">
              <p className="font-semibold flex items-center gap-1">
                <Lock size={12} /> {u.gold_tier_required ?? 'Member Tier Required'}
              </p>
              <p className="text-[11px] leading-relaxed">
                {fmtTpl(u.image_limit_tier_tpl ?? '{tier} tier allows up to {max} images. Upgrade your tier to upload more.', {
                  tier: tierDict.normal ?? 'Normal',
                  max: settings.normal_max_images,
                })}
              </p>
              <div className="pt-1">
                <Link
                  href="/seller/pay"
                  className="inline-block text-[11px] font-bold text-[#1769E0] hover:underline"
                >
                  {u.upgrade_cta_gold_premium ?? 'Upgrade to Gold or Premium'} →
                </Link>
              </div>
            </div>
          ) : (
            <form onSubmit={handleUrlImport} className="flex gap-2">
              <input
                type="url"
                value={urlInput}
                onChange={e => setUrlInput(e.target.value)}
                placeholder="https://example.com/item-photo.jpg"
                disabled={urlImporting}
                className="flex-1 text-xs px-3 py-2 rounded-lg border border-zinc-300 dark:border-zinc-700 bg-white dark:bg-zinc-800 text-zinc-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-[#1769E0]/40"
              />
              <button
                type="submit"
                disabled={urlImporting || !urlInput.trim()}
                className="bg-[#1769E0] hover:bg-[#1055BD] text-white text-xs font-bold px-3 py-2 rounded-lg disabled:opacity-50 inline-flex items-center gap-1 min-h-[36px]"
              >
                {urlImporting ? <Loader2 size={13} className="animate-spin" /> : 'Fetch & Save'}
              </button>
            </form>
          )}
        </div>
      )}

      {/* Hidden File Inputs */}
      <input
        ref={inputRef}
        type="file"
        accept={ACCEPTED_ATTR}
        multiple
        className="hidden"
        onChange={e => handleFiles(e.target.files)}
      />

      <input
        ref={cropInputRef}
        type="file"
        accept={ACCEPTED_ATTR}
        className="hidden"
        onChange={e => {
          if (e.target.files && e.target.files[0]) {
            setPendingCropFile(e.target.files[0]);
          }
        }}
      />

      {/* Interactive Crop Modal */}
      {pendingCropFile && (
        <ImageCropperModal
          file={pendingCropFile}
          cropShape="rect"
          aspectRatio={4 / 3}
          onCropComplete={(croppedFile) => {
            setPendingCropFile(null);
            uploadSingleFile(croppedFile, replaceIndex ?? undefined);
          }}
          onClose={() => {
            setPendingCropFile(null);
            setReplaceIndex(null);
          }}
        />
      )}

      {error && (
        <div className="flex items-center gap-2 text-xs text-red-500 bg-red-500/10 border border-red-500/20 rounded-xl px-3 py-2">
          <AlertCircle size={14} className="shrink-0" />
          <span>{error}</span>
        </div>
      )}
    </div>
  );
}
