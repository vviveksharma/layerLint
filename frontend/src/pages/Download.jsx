import { useState, useEffect } from 'react';
import { motion } from 'framer-motion';
import { FiDownload, FiArrowLeft, FiGithub, FiMonitor } from 'react-icons/fi';
import { SiApple, SiLinux } from 'react-icons/si';
import { Link } from 'react-router-dom';
import Navbar from '../components/Navbar';
import Footer from '../components/Footer';
import SEO from '../components/SEO';
import { MCPRUSH_LISTING_URL } from '../data/mcpLinks';

const RELEASES_URL = 'https://github.com/vviveksharma/layerLint/releases';

const Download = () => {
  const [selectedOS, setSelectedOS] = useState('Darwin');
  const [selectedArch, setSelectedArch] = useState('x86_64');
  const [selectedVersion, setSelectedVersion] = useState('');
  const [releases, setReleases] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (typeof window === 'undefined') return;
    fetch('https://api.github.com/repos/vviveksharma/layerLint/releases')
      .then((res) => {
        if (!res.ok) throw new Error(`GitHub API returned ${res.status}`);
        return res.json();
      })
      .then((data) => {
        // A rate-limit response is a JSON object, not an array.
        if (!Array.isArray(data)) throw new Error('Unexpected GitHub API response');
        const list = data.filter((release) => release && release.tag_name);
        setReleases(list);
        setSelectedVersion(list.length > 0 ? list[0].tag_name : '');
      })
      .catch(() => {
        setReleases([]);
        setSelectedVersion('');
      })
      .finally(() => setLoading(false));
  }, []);

  useEffect(() => {
    if (typeof window === 'undefined') return;
    const userAgent = window.navigator.userAgent.toLowerCase();
    if (userAgent.includes('mac')) {
      setSelectedOS('Darwin');
      setSelectedArch('arm64');
    } else if (userAgent.includes('linux')) {
      setSelectedOS('Linux');
      setSelectedArch('x86_64');
    } else if (userAgent.includes('win')) {
      setSelectedOS('Windows');
      setSelectedArch('x86_64');
    }
  }, []);

  const osOptions = [
    { name: 'macOS', value: 'Darwin', icon: SiApple, archs: ['arm64', 'x86_64'] },
    { name: 'Linux', value: 'Linux', icon: SiLinux, archs: ['x86_64', 'arm64'] },
    { name: 'Windows', value: 'Windows', icon: FiMonitor, archs: ['x86_64'] }
  ];

  const currentOS = osOptions.find(os => os.value === selectedOS);

  const buildDownloadURL = () => {
    if (!selectedVersion) return '';
    const release = releases.find(r => r.tag_name === selectedVersion);
    if (!release || !Array.isArray(release.assets)) return '';

    const ext = selectedOS === 'Windows' ? 'zip' : 'tar.gz';
    const version = selectedVersion.replace(/^v/, '');
    // Older releases used layerLint_*, newer ones layerlint_*. GitHub asset
    // URLs are case-sensitive, so only use a name that is really listed.
    const assetName = `layerlint_${version}_${selectedOS}_${selectedArch}.${ext}`.toLowerCase();
    const asset = release.assets.find(
      (candidate) => typeof candidate?.name === 'string' && candidate.name.toLowerCase() === assetName
    );

    return asset?.browser_download_url || '';
  };

  const getInstallCommand = () => {
    const url = buildDownloadURL();
    if (!url) {
      return `# Download unavailable, see ${RELEASES_URL}`;
    }
    if (selectedOS === 'Windows') {
      return '# Download and extract\nExpand-Archive layerlint.zip -DestinationPath .\n# Add layerlint.exe to PATH';
    }
    return `# Download and extract
curl -sSL ${url} | tar xz
chmod +x layerlint
sudo mv layerlint /usr/local/bin/`;
  };

  return (
    <div className="min-h-screen bg-gray-50">
      <SEO
        title="Download LayerLint"
        description="Download the Dockerfile linter for Linux, macOS, and Windows. Install script and GitHub releases."
        path="/download"
      />
      <Navbar />
      
      <main id="main" className="pt-32 pb-20 px-6">
        <div className="max-w-4xl mx-auto">
          {/* Back Button */}
          <Link to="/" className="inline-flex items-center gap-2 text-gray-500 hover:text-gray-900 transition-colors mb-8">
            <FiArrowLeft />
            <span>Back to Home</span>
          </Link>

          {/* Header */}
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            className="text-center mb-16"
          >
            <span className="text-sm font-medium text-gray-500 uppercase tracking-wider">Download</span>
            <h1 className="text-5xl md:text-6xl font-serif text-gray-900 mt-4 mb-6">
              Get LayerLint
            </h1>
            <p className="text-xl text-gray-600 max-w-2xl mx-auto">
              Choose your platform and start optimizing your Dockerfiles in seconds
            </p>
          </motion.div>

          {/* Download Section */}
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: 0.1 }}
            className="bg-white rounded-2xl p-8 shadow-lg mb-8"
          >
            {/* OS Selection */}
            <fieldset className="mb-6">
              <legend className="block text-gray-900 text-sm font-semibold mb-3">
                Operating System
              </legend>
              <div className="grid grid-cols-3 gap-4">
                {osOptions.map((os) => {
                  const Icon = os.icon;
                  return (
                    <motion.button
                      key={os.value}
                      whileHover={{ scale: 1.02 }}
                      whileTap={{ scale: 0.98 }}
                      onClick={() => {
                        setSelectedOS(os.value);
                        if (!os.archs.includes(selectedArch)) {
                          setSelectedArch(os.archs[0]);
                        }
                      }}
                      className={`p-4 rounded-xl border-2 transition-all ${
                        selectedOS === os.value
                          ? 'border-gray-900 bg-gray-900 text-white'
                          : 'border-gray-200 bg-white hover:border-gray-300 text-gray-900'
                      }`}
                    >
                      <Icon aria-hidden="true" className="w-8 h-8 mx-auto mb-2" />
                      <span className="text-sm font-medium">{os.name}</span>
                    </motion.button>
                  );
                })}
              </div>
            </fieldset>

            {/* Architecture Selection */}
            <fieldset className="mb-6">
              <legend className="block text-gray-900 text-sm font-semibold mb-3">
                Architecture
              </legend>
              <div className="flex gap-4">
                {currentOS?.archs.map((arch) => (
                  <motion.button
                    key={arch}
                    whileHover={{ scale: 1.02 }}
                    whileTap={{ scale: 0.98 }}
                    onClick={() => setSelectedArch(arch)}
                    className={`flex-1 py-3 rounded-xl border-2 transition-all ${
                      selectedArch === arch
                        ? 'border-gray-900 bg-gray-900 text-white'
                        : 'border-gray-200 bg-white hover:border-gray-300 text-gray-900'
                    }`}
                  >
                    <span className="font-mono text-sm font-medium">{arch}</span>
                  </motion.button>
                ))}
              </div>
            </fieldset>

            {/* Version Selection */}
            <div className="mb-8">
              <label htmlFor="version-select" className="block text-gray-900 text-sm font-semibold mb-3">
                Version
              </label>
              <select
                id="version-select"
                value={selectedVersion}
                onChange={(e) => setSelectedVersion(e.target.value)}
                disabled={loading}
                className="w-full bg-white border-2 border-gray-200 rounded-xl px-4 py-3 text-gray-900 focus:border-gray-900 focus:outline-none disabled:opacity-50 disabled:cursor-not-allowed"
              >
                {loading ? (
                  <option>Loading versions...</option>
                ) : releases.length === 0 ? (
                  <option value="">No versions available — see GitHub Releases</option>
                ) : (
                  releases.map((release, index) => (
                    <option key={release.tag_name} value={release.tag_name}>
                      {release.tag_name} {index === 0 ? '(latest)' : ''}
                    </option>
                  ))
                )}
              </select>
            </div>

            {/* Download Button */}
            {loading ? (
              <button
                type="button"
                disabled
                className="w-full bg-gray-900 text-white font-medium py-4 rounded-full flex items-center justify-center gap-3 opacity-50 cursor-not-allowed"
              >
                <FiDownload className="w-5 h-5" />
                Loading releases...
              </button>
            ) : buildDownloadURL() ? (
              <motion.a
                href={buildDownloadURL()}
                target="_blank"
                rel="noopener noreferrer"
                data-testid="download-button"
                whileHover={{ scale: 1.02 }}
                whileTap={{ scale: 0.98 }}
                className="w-full bg-gray-900 text-white font-medium py-4 rounded-full flex items-center justify-center gap-3 hover:bg-gray-800 transition-all"
              >
                <FiDownload className="w-5 h-5" />
                Download LayerLint {selectedVersion} for {currentOS?.name} ({selectedArch})
              </motion.a>
            ) : (
              <a
                href={RELEASES_URL}
                target="_blank"
                rel="noopener noreferrer"
                data-testid="download-button"
                className="w-full bg-gray-900 text-white font-medium py-4 rounded-full flex items-center justify-center gap-3 hover:bg-gray-800 transition-all"
              >
                <FiGithub className="w-5 h-5" />
                Download unavailable, see GitHub Releases
              </a>
            )}

            {/* Install Instructions */}
            <div className="mt-6 p-4 bg-gray-50 rounded-xl border border-gray-200">
              <p className="text-gray-900 text-xs font-semibold mb-2">Installation:</p>
              <pre tabIndex={0} role="region" aria-label="Install command" className="text-sm text-gray-700 font-mono whitespace-pre-wrap overflow-x-auto">
                {getInstallCommand()}
              </pre>
            </div>
          </motion.div>

          {/* Alternative Options */}
          <motion.div
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            transition={{ delay: 0.2 }}
            className="mt-8 text-center space-y-6"
          >
            <a
              href="https://github.com/vviveksharma/layerLint/releases"
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-2 text-gray-500 hover:text-gray-900 text-sm transition-colors"
            >
              <FiGithub className="w-4 h-4" />
              View all releases on GitHub
            </a>

            <div className="pt-6 border-t border-gray-200">
              <h3 className="text-gray-900 font-semibold mb-4">Other Installation Methods</h3>
              <div className="grid md:grid-cols-3 gap-4 text-left">
                <div className="bg-white rounded-xl p-6 border border-gray-200 hover:shadow-md transition-shadow">
                  <h4 className="text-gray-900 font-medium mb-3 text-base">Install Script (Linux/macOS)</h4>
                  <div tabIndex={0} role="region" aria-label="Install script command" className="bg-gray-50 p-4 rounded-lg overflow-x-auto">
                    <code className="text-xs text-gray-700 font-mono block break-all">
                      curl -sSL https://raw.githubusercontent.com/vviveksharma/layerLint/main/install.sh | bash
                    </code>
                  </div>
                </div>
                <div className="bg-white rounded-xl p-6 border border-gray-200 hover:shadow-md transition-shadow">
                  <h4 className="text-gray-900 font-medium mb-3 text-base">Build from Source</h4>
                  <div tabIndex={0} role="region" aria-label="Build from source commands" className="bg-gray-50 p-4 rounded-lg overflow-x-auto space-y-1">
                    <code className="text-xs text-gray-700 font-mono block break-all">
                      git clone https://github.com/vviveksharma/layerLint.git
                    </code>
                    <code className="text-xs text-gray-700 font-mono block">
                      cd layerLint && go build ./cmd/layerlint
                    </code>
                  </div>
                </div>
                <div className="bg-white rounded-xl p-6 border border-gray-200 hover:shadow-md transition-shadow">
                  <h4 className="text-gray-900 font-medium mb-3 text-base">Connect via MCP</h4>
                  <p className="text-xs text-gray-500 mb-3">
                    Read-only stdio server for Cursor, Claude Code, and Codex. Docker image:{' '}
                    <code className="text-gray-700">ghcr.io/vviveksharma/layerlint</code>.
                  </p>
                  <div className="bg-gray-50 p-4 rounded-lg overflow-x-auto space-y-2">
                    <code className="text-xs text-gray-700 font-mono block">layerlint mcp</code>
                    <code className="text-xs text-gray-700 font-mono block break-all">
                      {`{"mcpServers":{"layerlint":{"command":"layerlint","args":["mcp"]}}}`}
                    </code>
                  </div>
                  <div className="mt-3 flex flex-col gap-1 text-xs">
                    <a href="/docs/mcp" className="text-gray-600 underline hover:text-gray-900">
                      Full MCP guide
                    </a>
                    <a
                      href={MCPRUSH_LISTING_URL}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="text-gray-600 underline hover:text-gray-900"
                    >
                      Listed on MCPRush
                    </a>
                  </div>
                </div>
              </div>
            </div>
          </motion.div>
        </div>
      </main>

      <Footer />
    </div>
  );
};

export default Download;
