import React, { useEffect, useState, useRef } from 'react';
import { useParams } from 'react-router-dom';
import axios from '../../api/axiosConfig';
import Hls from 'hls.js';
import './StreamMovie.css';

const StreamMovie = () => {
    const { yt_id, video_id } = useParams();
    const [streamUrl, setStreamUrl] = useState(null);
    const [qualities, setQualities] = useState([]);
    const [currentQuality, setCurrentQuality] = useState('auto');
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState(null);
    const videoRef = useRef(null);
    const hlsRef = useRef(null);

    useEffect(() => {
        const fetchStreamUrl = async () => {
            if (!video_id) return;
            setLoading(true);
            try {
                const res = await axios.get(`/videos/${video_id}/stream`);
                const data = res.data.data || res.data;
                
                // Check if we have quality info (HLS ready)
                if (data.qualities && Object.keys(data.qualities).length > 0) {
                    setQualities(data.qualities);
                    // Use master playlist if available, otherwise default to first quality
                    const masterUrl = data.master_playlist_url;
                    if (masterUrl) {
                        setStreamUrl(masterUrl);
                        setCurrentQuality('auto');
                    } else {
                        // Fallback to first quality
                        const firstQuality = Object.values(data.qualities)[0];
                        setStreamUrl(firstQuality.hls_url || firstQuality.stream_url);
                        setCurrentQuality(firstQuality.quality);
                    }
                } else {
                    setError('Video is still processing. Please check back in a few minutes.');
                }
            } catch (err) {
                setError(err.response?.data?.error || 'Failed to get stream URL');
            } finally {
                setLoading(false);
            }
        };

        fetchStreamUrl();
    }, [video_id]);

    // Initialize HLS player for uploaded videos
    useEffect(() => {
        if (!streamUrl || !videoRef.current) return;

        const video = videoRef.current;

        if (Hls.isSupported()) {
            const hls = new Hls({
                enableWorker: true,
                lowLatencyMode: false,
            });
            
            hls.loadSource(streamUrl);
            hls.attachMedia(video);
            
            hls.on(Hls.Events.MANIFEST_PARSED, () => {
                console.log('HLS manifest loaded, ready to play');
            });

            hls.on(Hls.Events.ERROR, (event, data) => {
                console.error('HLS error:', data);
                if (data.fatal) {
                    switch (data.type) {
                        case Hls.ErrorTypes.NETWORK_ERROR:
                            console.error('Network error, trying to recover...');
                            hls.startLoad();
                            break;
                        case Hls.ErrorTypes.MEDIA_ERROR:
                            console.error('Media error, trying to recover...');
                            hls.recoverMediaError();
                            break;
                        default:
                            setError('Fatal error loading video');
                            hls.destroy();
                            break;
                    }
                }
            });

            hlsRef.current = hls;

            return () => {
                if (hlsRef.current) {
                    hlsRef.current.destroy();
                }
            };
        } else if (video.canPlayType('application/vnd.apple.mpegurl')) {
            // Safari native HLS support
            video.src = streamUrl;
        } else {
            setError('Your browser does not support HLS video streaming');
        }
    }, [streamUrl]);

    // Handle quality switching
    const switchQuality = (quality) => {
        if (!videoRef.current || !qualities) return;

        const currentTime = videoRef.current.currentTime;
        const isPlaying = !videoRef.current.paused;

        if (quality === 'auto') {
            // Switch to master playlist for adaptive bitrate
            setStreamUrl(Object.values(qualities)[0]?.hls_url?.split('/').slice(0, -1).join('/') + '/master.m3u8');
            setCurrentQuality('auto');
        } else {
            // Switch to specific quality
            const selectedQuality = qualities[quality];
            if (selectedQuality) {
                setStreamUrl(selectedQuality.hls_url);
                setCurrentQuality(quality);
            }
        }

        // Resume from same position after quality change
        setTimeout(() => {
            if (videoRef.current) {
                videoRef.current.currentTime = currentTime;
                if (isPlaying) {
                    videoRef.current.play();
                }
            }
        }, 100);
    };

    if (yt_id) {
        // Determine if it's a playlist (starts with 'PL') or a video
        const isPlaylist = yt_id && yt_id.startsWith('PL');
        const embedUrl = isPlaylist
            ? `https://www.youtube.com/embed/videoseries?list=${yt_id}`
            : `https://www.youtube.com/embed/${yt_id}`;

        return (
            <div className="react-player-container">
                <iframe
                    width="100%"
                    height="100%"
                    src={embedUrl}
                    frameBorder="0"
                    allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture"
                    allowFullScreen
                    title="YouTube video player"
                ></iframe>
            </div>
        );
    }

    // S3 / uploaded video with HLS
    if (video_id) {
        if (loading) return <div className="text-center mt-5"><h3>Loading stream...</h3></div>;
        if (error) return <div className="alert alert-danger mt-5">{error}</div>;
        if (!streamUrl) return <div className="text-center mt-5"><h3>No stream URL available</h3></div>;

        return (
            <div className="react-player-container">
                <video 
                    ref={videoRef}
                    controls 
                    width="100%" 
                    height="100%"
                    autoPlay
                    style={{ backgroundColor: '#000' }}
                >
                    Your browser does not support HLS video playback.
                </video>
                {qualities && Object.keys(qualities).length > 0 && (
                    <div className="quality-controls mt-3">
                        <div className="d-flex align-items-center gap-2">
                            <span className="text-white fw-bold">Quality:</span>
                            <button
                                className={`btn btn-sm ${currentQuality === 'auto' ? 'btn-primary' : 'btn-outline-light'}`}
                                onClick={() => switchQuality('auto')}
                            >
                                Auto
                            </button>
                            {Object.keys(qualities).sort((a, b) => {
                                const order = { '360p': 1, '480p': 2, '720p': 3, '1080p': 4 };
                                return order[a] - order[b];
                            }).map(quality => (
                                <button
                                    key={quality}
                                    className={`btn btn-sm ${currentQuality === quality ? 'btn-primary' : 'btn-outline-light'}`}
                                    onClick={() => switchQuality(quality)}
                                >
                                    {quality}
                                </button>
                            ))}
                        </div>
                    </div>
                )}
            </div>
        );
    }

    return <div>No video specified</div>;
};

export default StreamMovie;