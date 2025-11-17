/**
 * HLS Player Module
 * Handles HLS video streaming with P2P support
 */

class HLSPlayer {
    constructor(videoElement, options = {}) {
        this.video = videoElement;
        this.options = {
            autoplay: options.autoplay || false,
            debug: options.debug || false,
            maxBufferLength: options.maxBufferLength || 30,
            maxMaxBufferLength: options.maxMaxBufferLength || 60,
            ...options
        };

        this.hls = null;
        this.stats = {
            buffered: 0,
            loaded: 0,
            total: 0,
            bandwidth: 0,
            droppedFrames: 0
        };

        this.listeners = {
            onReady: [],
            onError: [],
            onProgress: [],
            onQualityChange: []
        };

        this.init();
    }

    init() {
        // Check if HLS.js is supported
        if (Hls.isSupported()) {
            this.initHLS();
        } else if (this.video.canPlayType('application/vnd.apple.mpegurl')) {
            // Native HLS support (Safari)
            this.initNative();
        } else {
            this.emitError('HLS is not supported in this browser');
        }
    }

    createCustomLoader() {
        const player = this;
        
        class CustomFragmentLoader extends Hls.DefaultConfig.loader {
            constructor(config) {
                super(config);
                this.chunkCounter = 0;
            }

            load(context, config, callbacks) {
                const url = context.url;
                
                // Check if this is a segment file (.ts)
                if (url.endsWith('.ts')) {
                    // Extract segment number from filename (e.g., segment_001.ts -> 1)
                    const match = url.match(/segment_(\d+)\.ts/);
                    if (match) {
                        const segmentNum = parseInt(match[1]);
                        
                        // Route through local API which will use P2P + HTTP fallback
                        context.url = `/api/chunk/${segmentNum}`;
                        player.log(`Routing segment ${segmentNum} through local API`);
                    }
                }
                
                // Call parent loader with modified context
                super.load(context, config, callbacks);
            }
        }
        
        return CustomFragmentLoader;
    }

    initHLS() {
        // Create custom fragment loader for P2P chunk routing
        const customLoader = this.createCustomLoader();
        
        this.hls = new Hls({
            debug: this.options.debug,
            maxBufferLength: this.options.maxBufferLength,
            maxMaxBufferLength: this.options.maxMaxBufferLength,
            enableWorker: true,
            lowLatencyMode: true,
            backBufferLength: 90,
            fLoader: customLoader
        });

        // Attach HLS events
        this.hls.on(Hls.Events.MEDIA_ATTACHED, () => {
            this.log('Media attached');
        });

        this.hls.on(Hls.Events.MANIFEST_PARSED, (event, data) => {
            this.log('Manifest loaded, found ' + data.levels.length + ' quality levels');
            this.emit('onReady', { levels: data.levels });
            
            if (this.options.autoplay) {
                this.play();
            }
        });

        this.hls.on(Hls.Events.ERROR, (event, data) => {
            this.handleError(data);
        });

        this.hls.on(Hls.Events.FRAG_LOADED, (event, data) => {
            this.updateStats(data);
            this.emit('onProgress', this.stats);
        });

        this.hls.on(Hls.Events.LEVEL_SWITCHED, (event, data) => {
            this.log('Quality switched to level ' + data.level);
            this.emit('onQualityChange', data);
        });

        this.hls.attachMedia(this.video);

        // Video element events
        this.video.addEventListener('timeupdate', () => {
            this.updateBufferStats();
        });
    }

    initNative() {
        this.log('Using native HLS support');
        
        this.video.addEventListener('loadedmetadata', () => {
            this.emit('onReady', {});
            if (this.options.autoplay) {
                this.play();
            }
        });

        this.video.addEventListener('error', (e) => {
            this.emitError('Video error: ' + e.message);
        });
    }

    loadSource(url) {
        this.log('Loading source: ' + url);
        
        if (this.hls) {
            this.hls.loadSource(url);
        } else {
            // Native HLS
            this.video.src = url;
        }
    }

    play() {
        const promise = this.video.play();
        if (promise !== undefined) {
            promise.catch(error => {
                this.log('Autoplay prevented: ' + error.message);
                // Show play button overlay or notification
            });
        }
    }

    pause() {
        this.video.pause();
    }

    setVolume(volume) {
        this.video.volume = Math.max(0, Math.min(1, volume));
    }

    setQuality(levelIndex) {
        if (this.hls) {
            this.hls.currentLevel = levelIndex;
        }
    }

    setAutoQuality() {
        if (this.hls) {
            this.hls.currentLevel = -1; // Auto quality
        }
    }

    getCurrentQuality() {
        if (this.hls) {
            return this.hls.currentLevel;
        }
        return 0;
    }

    getQualities() {
        if (this.hls && this.hls.levels) {
            return this.hls.levels.map((level, index) => ({
                index: index,
                height: level.height,
                width: level.width,
                bitrate: level.bitrate,
                name: level.height + 'p'
            }));
        }
        return [];
    }

    updateStats(data) {
        if (data.stats) {
            this.stats.loaded = data.stats.loaded || 0;
            this.stats.total = data.stats.total || 0;
            this.stats.bandwidth = data.stats.bw || 0;
        }
    }

    updateBufferStats() {
        if (this.video.buffered.length > 0) {
            const currentTime = this.video.currentTime;
            const bufferedEnd = this.video.buffered.end(this.video.buffered.length - 1);
            this.stats.buffered = bufferedEnd - currentTime;
        }

        // Check for dropped frames
        if (this.video.getVideoPlaybackQuality) {
            const quality = this.video.getVideoPlaybackQuality();
            this.stats.droppedFrames = quality.droppedVideoFrames;
        }
    }

    getStats() {
        return {
            ...this.stats,
            currentTime: this.video.currentTime,
            duration: this.video.duration,
            paused: this.video.paused,
            volume: this.video.volume,
            quality: this.getCurrentQuality()
        };
    }

    // Event listeners
    on(event, callback) {
        if (this.listeners[event]) {
            this.listeners[event].push(callback);
        }
    }

    emit(event, data) {
        if (this.listeners[event]) {
            this.listeners[event].forEach(callback => callback(data));
        }
    }

    handleError(data) {
        if (data.fatal) {
            switch (data.type) {
                case Hls.ErrorTypes.NETWORK_ERROR:
                    this.log('Fatal network error encountered, trying to recover...');
                    this.hls.startLoad();
                    break;
                case Hls.ErrorTypes.MEDIA_ERROR:
                    this.log('Fatal media error encountered, trying to recover...');
                    this.hls.recoverMediaError();
                    break;
                default:
                    this.emitError('Fatal error, cannot recover: ' + data.details);
                    this.destroy();
                    break;
            }
        } else {
            this.log('Non-fatal error: ' + data.details);
        }
    }

    emitError(message) {
        this.log('ERROR: ' + message);
        this.emit('onError', { message });
    }

    log(message) {
        if (this.options.debug) {
            console.log('[HLS Player]', message);
        }
    }

    destroy() {
        if (this.hls) {
            this.hls.destroy();
            this.hls = null;
        }
        this.video.src = '';
        this.listeners = {
            onReady: [],
            onError: [],
            onProgress: [],
            onQualityChange: []
        };
    }
}

// Export for use in modules or global scope
if (typeof module !== 'undefined' && module.exports) {
    module.exports = HLSPlayer;
}
