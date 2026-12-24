import { useState, useEffect } from 'react';
import { useTranslation } from 'react-i18next';
import { StartFTPServer, StopFTPServer, OpenDirectoryDialog, LoadConfig, SaveConfig, SetAutoStart, IsServerRunning, MinimizeToTray, GetServerAddresses } from "../wailsjs/go/main/App";
import { WindowMinimise, Quit } from "../wailsjs/runtime/runtime";
import LanguageSwitch from './components/LanguageSwitch';
import './i18n';

const inputClass = "h-9 w-full min-w-0 rounded-lg border border-gray-300 bg-white px-3 text-sm text-gray-900 shadow-sm placeholder-gray-400 transition-colors focus:border-indigo-500 focus:outline-none focus:ring-1 focus:ring-indigo-500 disabled:bg-gray-50 disabled:text-gray-500";
const selectButtonClass = "h-9 shrink-0 whitespace-nowrap rounded-lg bg-indigo-500 px-3 text-sm font-medium text-white shadow-sm transition-colors hover:bg-indigo-600 focus:outline-none focus:ring-2 focus:ring-indigo-500 focus:ring-offset-2 disabled:cursor-not-allowed disabled:bg-gray-400";

function Field({ label, htmlFor, children }) {
    const isChinese = /[\u3400-\u9fff]/.test(label);
    return (
        <div className="flex items-center gap-1.5">
            <label
                htmlFor={htmlFor}
                className={`${isChinese ? 'label-justify w-[3.75rem] text-left' : 'w-24 text-right'} shrink-0 text-[13px] font-medium text-gray-700`}
            >
                {label}
            </label>
            <div className="min-w-0 flex-1">{children}</div>
        </div>
    );
}

function App() {
    const { t } = useTranslation();
    const [config, setConfig] = useState({
        RootDir: '',
        Username: '',
        Password: '',
        Port: '',
        AutoStart: false,
        ListenMode: 'ipv4'
    });
    const [status, setStatus] = useState('');
    const [isRunning, setIsRunning] = useState(false);
    const [configLoaded, setConfigLoaded] = useState(false);
    const [serverAddresses, setServerAddresses] = useState([]);
    const [copiedIndex, setCopiedIndex] = useState(-1);

    const copyToClipboard = async (text, index) => {
        try {
            await navigator.clipboard.writeText(text);
            setCopiedIndex(index);
            setTimeout(() => {
                setCopiedIndex(-1);
            }, 2000);
        } catch (err) {
            console.error('Copy failed:', err);
        }
    };

    useEffect(() => {
        if (!configLoaded) {
            const loadSavedConfig = async () => {
                try {
                    const savedConfig = await LoadConfig();
                    console.log('Saved config:', savedConfig);
                    setConfig(savedConfig);

                    // 检查服务器状态
                    const running = await IsServerRunning();
                    setIsRunning(running);
                    if (running) {
                        setStatus(t('messages.serverStarted'));
                    }

                    setConfigLoaded(true);
                } catch (error) {
                    console.error('Load config error:', error);
                    setStatus(t('messages.loadConfigError') + ': ' + error);
                }
            };
            loadSavedConfig();
        }
    }, [configLoaded, t]);

    // 当配置改变时保存
    useEffect(() => {
        if (configLoaded) {
            const saveConfig = async () => {
                try {
                    await SaveConfig(config);
                    console.log('Config saved');
                } catch (error) {
                    console.error('Save config error:', error);
                    setStatus(t('messages.saveConfigError') + ': ' + error);
                }
            };
            saveConfig();
        }
    }, [config, configLoaded, t]);

    const updateServerAddresses = async () => {
        if (!isRunning) {
            setServerAddresses([]);
            return;
        }
        const addresses = await GetServerAddresses();
        setServerAddresses(addresses || []);
    };

    useEffect(() => {
        updateServerAddresses();
    }, [isRunning, config.Port, config.ListenMode]);

    const handleAutoStartChange = async (e) => {
        const checked = e.target.checked;
        try {
            await SetAutoStart(checked);
            setConfig(prev => ({ ...prev, AutoStart: checked }));
        } catch (error) {
            console.error('Set auto start error:', error);
            setStatus(t('messages.setAutoStartError') + ': ' + error);
        }
    };

    const handleSelectFolder = async () => {
        try {
            const selectedDir = await OpenDirectoryDialog();
            if (selectedDir) {
                setConfig(prev => ({ ...prev, RootDir: selectedDir }));
            }
        } catch (error) {
            setStatus(t('messages.selectDirError') + ': ' + error);
        }
    };

    const handleStartServer = async () => {
        try {
            await StartFTPServer(config);
            setIsRunning(true);
            setStatus(t('messages.serverStarted'));
        } catch (error) {
            setStatus(t('messages.startServerError') + ': ' + error);
        }
    };

    const handleStopServer = async () => {
        try {
            await StopFTPServer();
            setIsRunning(false);
            setStatus(t('messages.serverStopped'));
        } catch (error) {
            setStatus(t('messages.stopServerError') + ': ' + error);
        }
    };

    const handleMinimize = async () => {
        try {
            await MinimizeToTray();
        } catch (error) {
            console.error('Minimize error:', error);
        }
    };

    return (
        <div className="h-screen overflow-hidden bg-gradient-to-br from-blue-50 to-indigo-100 select-none">
            <div className="mx-auto flex h-full max-w-2xl flex-col bg-white/80 shadow-2xl backdrop-blur-xl">
                {/* 标题栏 */}
                <header className="flex h-10 shrink-0 items-center justify-between bg-white/50 px-4 backdrop-blur-sm" style={{ "--wails-draggable": "drag" }}>
                    <div className="truncate pr-3 text-sm font-semibold text-gray-700">{t('title')}</div>
                    <div className="flex items-center gap-1">
                        <LanguageSwitch />
                        <button
                            onClick={handleMinimize}
                            className="rounded-lg p-1.5 transition-colors duration-150 hover:bg-gray-200/50"
                            aria-label={t('buttons.minimize')}
                        >
                            <svg className="h-4 w-4 text-gray-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M20 12H4" />
                            </svg>
                        </button>
                        <button
                            onClick={Quit}
                            className="rounded-lg p-1.5 transition-colors duration-150 hover:bg-red-100/50"
                            aria-label={t('buttons.close')}
                        >
                            <svg className="h-4 w-4 text-red-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
                            </svg>
                        </button>
                    </div>
                </header>

                {/* 主要内容：单屏，不滚动；只有出现异常长文本时才允许滚动 */}
                <main className="app-main min-h-0 flex-1 overflow-y-auto text-left">
                    <div className="form-stack flex flex-col">
                        <Field label={t('settings.rootDir')} htmlFor="rootDir">
                            <div className="flex gap-2">
                                <input
                                    id="rootDir"
                                    type="text"
                                    value={config.RootDir}
                                    onChange={(e) => setConfig(prev => ({ ...prev, RootDir: e.target.value }))}
                                    disabled={isRunning}
                                    className={inputClass}
                                    placeholder={t('tooltips.rootDir')}
                                />
                                <button
                                    onClick={handleSelectFolder}
                                    disabled={isRunning}
                                    className={selectButtonClass}
                                >
                                    {t('settings.selectDir')}
                                </button>
                            </div>
                        </Field>

                        <Field label={t('settings.username')} htmlFor="username">
                            <input
                                id="username"
                                type="text"
                                value={config.Username}
                                onChange={(e) => setConfig(prev => ({ ...prev, Username: e.target.value }))}
                                disabled={isRunning}
                                className={inputClass}
                                placeholder={t('settings.username')}
                            />
                        </Field>

                        <Field label={t('settings.password')} htmlFor="password">
                            <input
                                id="password"
                                type="password"
                                value={config.Password}
                                onChange={(e) => setConfig(prev => ({ ...prev, Password: e.target.value }))}
                                disabled={isRunning}
                                className={inputClass}
                                placeholder={t('settings.password')}
                            />
                        </Field>

                        <Field label={t('settings.port')} htmlFor="port">
                            <input
                                id="port"
                                type="text"
                                value={config.Port}
                                onChange={(e) => setConfig(prev => ({ ...prev, Port: e.target.value }))}
                                disabled={isRunning}
                                className={inputClass}
                                placeholder={t('tooltips.port')}
                            />
                        </Field>

                        <Field label={t('settings.listenMode')} htmlFor="listenMode">
                            <select
                                id="listenMode"
                                value={config.ListenMode}
                                onChange={(e) => setConfig(prev => ({ ...prev, ListenMode: e.target.value }))}
                                disabled={isRunning}
                                className={inputClass}
                            >
                                <option value="ipv4">{t('settings.listenIPv4')}</option>
                                <option value="ipv6">{t('settings.listenIPv6')}</option>
                                <option value="both">{t('settings.listenBoth')}</option>
                            </select>
                        </Field>

                        <Field label={t('settings.autoStart')} htmlFor="autoStart">
                            <input
                                type="checkbox"
                                id="autoStart"
                                checked={config.AutoStart}
                                onChange={handleAutoStartChange}
                                className="h-4 w-4 rounded border-gray-300 text-indigo-600 focus:ring-indigo-500"
                            />
                        </Field>

                        <button
                            onClick={isRunning ? handleStopServer : handleStartServer}
                            className={`h-10 w-full rounded-xl text-sm font-semibold text-white shadow-lg transition-all duration-150 ease-in-out focus:outline-none ${
                                isRunning
                                    ? 'bg-gradient-to-r from-red-600 to-pink-600 hover:from-red-700 hover:to-pink-700'
                                    : 'bg-gradient-to-r from-indigo-600 to-blue-600 hover:from-indigo-700 hover:to-blue-700'
                            }`}
                        >
                            {isRunning ? t('settings.stop') : t('settings.start')}
                        </button>

                        <div className={`server-status ${isRunning ? 'running' : 'stopped'}`}>
                            <div className="status-message">
                                <span className="status-text">{isRunning ? t('messages.serverStarted') : t('messages.serverStopped')}</span>
                                {isRunning && serverAddresses.map((address, index) => (
                                    <div className="server-address" key={address}>
                                        <span className="address">{address}</span>
                                        <div className="copy-container">
                                            <button
                                                className="copy-button"
                                                onClick={() => copyToClipboard(address, index)}
                                            >
                                                {t('buttons.copy')}
                                            </button>
                                            {copiedIndex === index && (
                                                <div className="copy-notification">
                                                    {t('messages.copied')}
                                                </div>
                                            )}
                                        </div>
                                    </div>
                                ))}
                            </div>
                        </div>
                    </div>
                </main>
            </div>
            <style>{`
                .app-main {
                    padding: 20px 16px;
                }
                .form-stack {
                    gap: 32px;
                }
                @media (max-height: 663px) {
                    .app-main {
                        padding: 12px 16px;
                    }
                    .form-stack {
                        gap: 12px;
                    }
                }
                .label-justify {
                    text-align: justify;
                    text-align-last: justify;
                    text-justify: inter-character;
                }
                .server-status {
                    padding: 10px 12px;
                    border-radius: 10px;
                    min-height: 72px;
                    display: flex;
                    flex-direction: column;
                    justify-content: center;
                    transition: background-color 0.3s ease;
                }
                .server-status.running {
                    background: #e8f5e9;
                }
                .server-status.stopped {
                    background: #ffebee;
                }
                .status-message {
                    text-align: center;
                    color: #37474f;
                    display: flex;
                    flex-direction: column;
                    gap: 5px;
                }
                .status-text {
                    font-size: 14px;
                    font-weight: 500;
                }
                .server-address {
                    width: 100%;
                    min-height: 30px;
                    display: flex;
                    align-items: center;
                    gap: 8px;
                }
                .address {
                    flex: 1 1 auto;
                    min-width: 0;
                    font-family: ui-monospace, SFMono-Regular, Consolas, monospace;
                    font-size: 12px;
                    background: rgba(255, 255, 255, 0.72);
                    padding: 4px 9px;
                    border-radius: 6px;
                    color: #212529;
                    text-align: center;
                    word-break: break-all;
                }
                .copy-container {
                    position: relative;
                    flex-shrink: 0;
                }
                .copy-button {
                    padding: 5px 10px;
                    background: #4a90e2;
                    color: white;
                    border: none;
                    border-radius: 6px;
                    cursor: pointer;
                    font-size: 13px;
                    transition: all 0.2s;
                }
                .copy-button:hover {
                    background: #357abd;
                    transform: translateY(-1px);
                }
                .copy-button:active {
                    transform: translateY(0);
                }
                .copy-notification {
                    position: absolute;
                    bottom: calc(100% + 5px);
                    left: 50%;
                    transform: translateX(-50%);
                    background: rgba(0, 0, 0, 0.8);
                    color: white;
                    padding: 4px 8px;
                    border-radius: 4px;
                    font-size: 12px;
                    white-space: nowrap;
                    animation: fadeIn 0.2s ease;
                }
                @keyframes fadeIn {
                    from {
                        opacity: 0;
                        transform: translate(-50%, 5px);
                    }
                    to {
                        opacity: 1;
                        transform: translate(-50%, 0);
                    }
                }
            `}</style>
        </div>
    );
}

export default App;
