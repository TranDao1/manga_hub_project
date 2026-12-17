// MangaHub App JavaScript

let token = localStorage.getItem('token');
let currentUser = localStorage.getItem('username');
let ws;
let currentChatBox = null; // Track which chat box the current WS connection uses

// Global state for manga details
let currentManga = null;
let currentChapterIndex = -1;
let userLibrary = new Set(); // Stores IDs of manga in library

// --- UI TOGGLES ---
function showRegister() {
    document.getElementById('auth-section').classList.add('hidden');
    document.getElementById('register-section').classList.remove('hidden');
}

function showLogin() {
    document.getElementById('register-section').classList.add('hidden');
    document.getElementById('auth-section').classList.remove('hidden');
}

function hideAllSections() {
    document.getElementById('dashboard-section').classList.add('hidden');
    document.getElementById('library-section').classList.add('hidden');
    document.getElementById('profile-section').classList.add('hidden');
    document.getElementById('detail-section').classList.add('hidden');
    document.getElementById('chapter-section').classList.add('hidden');
}

function showDashboard() {
    hideAllSections();
    document.getElementById('dashboard-section').classList.remove('hidden');
}

async function showLibrary() {
    hideAllSections();
    document.getElementById('library-section').classList.remove('hidden');

    const grid = document.getElementById('library-grid');
    const empty = document.getElementById('library-empty');
    grid.innerHTML = '<p>Loading...</p>';
    empty.classList.add('hidden');

    try {
        const res = await fetch('/api/users/library', {
            headers: { 'Authorization': 'Bearer ' + token }
        });
        const json = await res.json();

        grid.innerHTML = '';

        if (json.data && json.data.length > 0) {
            json.data.forEach(m => {
                const progress = m.total_chapters > 0
                    ? Math.round((m.current_chapter / m.total_chapters) * 100)
                    : 0;

                const statusEmoji = {
                    'reading': '📖',
                    'completed': '✅',
                    'plan_to_read': '📝',
                    'on_hold': '⏸️',
                    'dropped': '❌'
                }[m.status] || '📚';

                const div = document.createElement('div');
                div.style.cssText = 'border:1px solid #ddd; border-radius:8px; padding:10px; cursor:pointer; transition:box-shadow 0.2s;';
                div.onmouseover = () => div.style.boxShadow = '0 4px 8px rgba(0,0,0,0.1)';
                div.onmouseout = () => div.style.boxShadow = 'none';
                div.onclick = () => loadMangaDetail(m.manga_id);

                div.innerHTML = `
                    <img src="/api/manga/${encodeURIComponent(m.manga_id)}/cover" 
                         style="width:100%; height:180px; object-fit:cover; border-radius:4px; margin-bottom:10px;">
                    <strong style="display:block; margin-bottom:5px; overflow:hidden; text-overflow:ellipsis; white-space:nowrap;">${m.title}</strong>
                    <div style="font-size:0.85em; color:#666;">
                        ${statusEmoji} ${m.status.replace('_', ' ')}
                    </div>
                    <div style="margin-top:8px;">
                        <div style="background:#eee; border-radius:4px; height:8px; overflow:hidden;">
                            <div style="background:#007bff; height:100%; width:${progress}%;"></div>
                        </div>
                        <div style="font-size:0.75em; color:#888; margin-top:3px;">
                            Ch ${m.current_chapter}/${m.total_chapters} (${progress}%)
                        </div>
                    </div>
                `;
                grid.appendChild(div);
            });
        } else {
            empty.classList.remove('hidden');
        }
    } catch (e) {
        console.error('Failed to load library', e);
        grid.innerHTML = '<p style="color:red;">Error loading library</p>';
    }
}

async function showProfile() {
    hideAllSections();
    document.getElementById('profile-section').classList.remove('hidden');
    document.getElementById('profile-username').innerText = currentUser;

    // Get user ID from token (JWT decode)
    let userId = currentUser; // Fallback
    try {
        const payload = JSON.parse(atob(token.split('.')[1]));
        userId = payload.user_id || currentUser;
    } catch (e) { }

    try {
        const res = await fetch(`/api/users/${userId}/stats`, {
            headers: { 'Authorization': 'Bearer ' + token }
        });
        const json = await res.json();
        const stats = json.stats || {};

        document.getElementById('stat-total-manga').innerText = stats.total_manga_in_library || 0;
        document.getElementById('stat-chapters-read').innerText = stats.total_chapters_read || 0;
        document.getElementById('stat-reviews').innerText = stats.total_reviews || 0;
        document.getElementById('stat-bookmarks').innerText = stats.total_bookmarks || 0;
        document.getElementById('stat-avg-rating').innerText = (stats.average_rating_given || 0).toFixed(1);
        document.getElementById('stat-fav-author').innerText = stats.favorite_author || 'N/A';

        // Status breakdown
        const breakdown = document.getElementById('status-breakdown');
        breakdown.innerHTML = '';

        const statusLabels = {
            'reading': '📖 Reading',
            'completed': '✅ Completed',
            'plan_to_read': '📝 Plan to Read',
            'on_hold': '⏸️ On Hold',
            'dropped': '❌ Dropped'
        };

        if (stats.status_breakdown && Object.keys(stats.status_breakdown).length > 0) {
            for (const [status, count] of Object.entries(stats.status_breakdown)) {
                const label = statusLabels[status] || status;
                const div = document.createElement('div');
                div.style.cssText = 'padding:5px 0; border-bottom:1px solid #eee;';
                div.innerHTML = `${label}: <strong>${count}</strong>`;
                breakdown.appendChild(div);
            }
        } else {
            breakdown.innerHTML = '<p style="color:#888;">No reading activity yet</p>';
        }

    } catch (e) {
        console.error('Failed to load profile stats', e);
    }

    // Load Bookmarks
    await loadUserBookmarks();
}

// --- AUTH LOGIC ---
async function checkAuth() {
    if (token) {
        document.getElementById('auth-section').classList.add('hidden');
        document.getElementById('register-section').classList.add('hidden');

        if (document.getElementById('detail-section').classList.contains('hidden') &&
            document.getElementById('chapter-section').classList.contains('hidden')) {
            document.getElementById('dashboard-section').classList.remove('hidden');
        }

        document.getElementById('user-controls').classList.remove('hidden');
        document.getElementById('display-user').innerText = currentUser;

        await refreshLibrary(); // Fetch library to update Set
    } else {
        document.getElementById('auth-section').classList.remove('hidden');
        document.getElementById('dashboard-section').classList.add('hidden');
        document.getElementById('detail-section').classList.add('hidden');
        document.getElementById('chapter-section').classList.add('hidden');
        document.getElementById('user-controls').classList.add('hidden');
    }
}

async function refreshLibrary() {
    if (!token) return;
    try {
        const res = await fetch('/api/users/library', {
            headers: { 'Authorization': 'Bearer ' + token }
        });
        const json = await res.json();
        userLibrary.clear();
        if (json.data) {
            json.data.forEach(m => userLibrary.add(m.manga_id));
        }
    } catch (e) {
        console.error("Failed to fetch library", e);
    }
}

async function login() {
    const user = document.getElementById('username').value;
    const pass = document.getElementById('password').value;

    try {
        const res = await fetch('/api/auth/login', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username: user, password: pass })
        });
        const data = await res.json();

        if (res.ok) {
            token = data.token;
            currentUser = data.user.username;
            localStorage.setItem('token', token);
            localStorage.setItem('username', currentUser);
            checkAuth();
        } else {
            alert('Login failed: ' + data.error);
        }
    } catch (e) {
        console.error(e);
        alert('Connection error');
    }
}

async function register() {
    const user = document.getElementById('reg-username').value;
    const email = document.getElementById('reg-email').value;
    const pass = document.getElementById('reg-password').value;

    if (!user || !email || !pass) {
        alert("Please fill all fields");
        return;
    }

    try {
        const res = await fetch('/api/auth/register', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username: user, email: email, password: pass })
        });
        const data = await res.json();

        if (res.ok || res.status === 201) {
            alert('Registration successful! Please login.');
            showLogin();
        } else {
            alert('Registration failed: ' + data.error);
        }
    } catch (e) {
        console.error(e);
        alert('Connection error during registration');
    }
}

function logout() {
    localStorage.clear();
    location.reload();
}

// --- DASHBOARD LOGIC ---
async function searchManga() {
    const query = document.getElementById('search-query').value;
    const res = await fetch(`/api/manga?q=${query}`);
    const json = await res.json();

    const list = document.getElementById('manga-results');
    list.innerHTML = '';

    if (json.data) {
        json.data.forEach(m => {
            const div = document.createElement('div');
            div.className = 'manga-item';
            div.innerHTML = `
                <div>
                    <strong>${m.title}</strong>
                    <div style="font-size:0.8em; color:#666;">${m.genres ? m.genres.join(', ') : ''}</div>
                </div>
                <button onclick="loadMangaDetail('${m.id}')" style="width:auto; font-size:0.9em">View Details</button>
            `;
            list.appendChild(div);
        });
    } else {
        list.innerHTML = '<p>No results found.</p>';
    }
}

// --- DETAIL VIEW LOGIC ---
async function loadMangaDetail(id) {
    try {
        const res = await fetch(`/api/manga/${id}`);
        if (!res.ok) throw new Error("Failed to fetch manga");

        const data = await res.json();
        const manga = data.manga;
        const chapters = data.chapters || [];

        currentManga = { ...manga, chapters: chapters };

        document.getElementById('dt-title').innerText = manga.title || 'Unknown Title';
        document.getElementById('dt-author').innerText = manga.author || 'Unknown Author';
        document.getElementById('dt-status').innerText = manga.status || 'Unknown';
        document.getElementById('dt-genres').innerText = manga.genres ? manga.genres.join(', ') : 'None';
        document.getElementById('dt-desc').innerText = manga.description || 'No description available.';
        document.getElementById('dt-total-chapters').innerText = `(${chapters.length || 0})`;
        const coverImage = document.getElementById('dt-cover');
        coverImage.onerror = () => {
            coverImage.onerror = null;
            coverImage.src = 'https://via.placeholder.com/150x225?text=No+Cover';
        };
        coverImage.src = `/api/manga/${encodeURIComponent(manga.id)}/cover`;

        // FETCH RATINGS & REVIEWS
        try {
            const rRes = await fetch(`/api/manga/${id}/ratings`);
            const rData = await rRes.json();
            const avg = rData.average_rating ? rData.average_rating.toFixed(1) : 'N/A';
            const reviewsList = rData.data || []; // API returns 'data' not 'reviews'

            document.getElementById('dt-rating').innerText = `${avg} (${reviewsList.length} reviews)`;

            // Populate Reviews
            const reviewsContainer = document.getElementById('dt-reviews');
            if (reviewsContainer) {
                reviewsContainer.innerHTML = '';
                if (reviewsList.length > 0) {
                    reviewsList.forEach(r => {
                        // Create review entry (show all reviews, even without text)
                        const div = document.createElement('div');
                        div.style.cssText = 'border-bottom:1px solid #f0f0f0; padding:8px 0; font-size:0.9em;';
                        div.innerHTML = `
                            <div><strong style="color:#007bff;">${r.username}</strong> <span style="color:#ffc107;">★${r.rating}</span></div>
                            ${r.text ? `<div style="color:#333;">${r.text}</div>` : ''}
                            <div style="font-size:0.75em; color:#888;">${new Date(r.timestamp * 1000).toLocaleDateString()}</div>
                        `;
                        reviewsContainer.appendChild(div);
                    });
                }

                if (reviewsContainer.innerHTML === '') {
                    reviewsContainer.innerHTML = '<div style="color:#888; font-style:italic;">No reviews yet</div>';
                }
            }

        } catch (e) {
            document.getElementById('dt-rating').innerText = 'N/A';
        }

        // ... rest ...
        const btnContainer = document.getElementById('dt-action-container');
        if (!btnContainer) {
            let container = document.getElementById('dt-library-controls');
            if (!container) {
                container = document.createElement('div');
                container.id = 'dt-library-controls';
                container.style.marginTop = '10px';
                document.querySelector('.detail-info').appendChild(container);
            }
            container.innerHTML = '';

            if (userLibrary.has(currentManga.id)) {
                container.innerHTML = '<span style="color:green; font-weight:bold;">✓ In Library</span>';
            } else {
                const btn = document.createElement('button');
                btn.innerText = 'Add to Library';
                btn.style.width = 'auto';
                btn.className = 'secondary';
                btn.onclick = () => addToLibrary(currentManga.id);
                container.appendChild(btn);
            }
        }

        const chapterList = document.getElementById('dt-chapter-list');
        chapterList.innerHTML = '';
        if (currentManga.chapters && currentManga.chapters.length > 0) {
            currentManga.chapters.forEach((ch, index) => {
                const div = document.createElement('div');
                div.className = 'chapter-item';
                const chNum = currentManga.chapters.length - index;
                const displayTitle = ch.title ? ch.title : `Chapter ${chNum}`;
                div.innerHTML = `<strong>#${chNum}</strong> - ${displayTitle}`;
                div.onclick = () => loadChapter(index);
                chapterList.appendChild(div);
            });
        } else {
            chapterList.innerHTML = '<div style="padding:10px;">No chapters found.</div>';
        }

        hideAllSections();
        document.getElementById('detail-section').classList.remove('hidden');

        connectToChat(currentManga.id, `Room: ${currentManga.title}`, 'dt-chat-box');
        document.getElementById('dt-room-name').innerText = currentManga.title || 'Unknown';

    } catch (e) {
        console.error(e);
        alert("Error loading details");
    }
}

async function loadBookmarkedChapter(mangaId, chapterNum) {
    try {
        await loadMangaDetail(mangaId);
        // Find chapter index
        // Since we know chapters are reversed (latest first), and chapterNum is the 1-based index from the bottom
        // Logic in display was: chNum = length - index
        // So: index = length - chNum
        if (currentManga && currentManga.chapters) {
            const index = currentManga.chapters.length - chapterNum;
            if (index >= 0 && index < currentManga.chapters.length) {
                loadChapter(index);
            } else {
                alert(`Chapter ${chapterNum} not found in chapter list.`);
            }
        }
    } catch (e) {
        console.error("Failed to load bookmark", e);
    }
}

async function loadUserBookmarks() {
    const container = document.getElementById('bookmarks-list');
    if (!container) return;

    container.innerHTML = '<p>Loading bookmarks...</p>';

    try {
        const res = await fetch('/api/users/bookmarks', {
            headers: { 'Authorization': 'Bearer ' + token }
        });
        const json = await res.json();

        container.innerHTML = '';

        if (json.data && json.data.length > 0) {
            json.data.forEach(b => {
                const div = document.createElement('div');
                div.style.cssText = 'padding:10px; border-bottom:1px solid #eee; cursor:pointer;';
                // CHANGE: Call loadBookmarkedChapter instead of loadMangaDetail
                div.onclick = () => loadBookmarkedChapter(b.manga_id, b.chapter);
                div.innerHTML = `
                    <strong>${b.manga_title}</strong> - Chapter ${b.chapter}
                    ${b.note ? `<div style="font-size:0.85em; color:#666;">📝 ${b.note}</div>` : ''}
                    <div style="font-size:0.75em; color:#888;">${new Date(b.created_at).toLocaleDateString()}</div>
                `;

                // Add Delete Button
                const delBtn = document.createElement('button');
                delBtn.innerText = '🗑️';
                delBtn.style.cssText = 'float:right; width:auto; padding:2px 6px; font-size:0.8em; margin-top:-20px;';
                delBtn.className = 'danger';
                delBtn.onclick = (e) => {
                    e.stopPropagation();
                    deleteBookmark(b.id);
                };
                div.appendChild(delBtn);

                container.appendChild(div);
            });
        } else {
            container.innerHTML = '<p style="color:#888;">No bookmarks yet</p>';
        }
    } catch (e) {
        console.error('Failed to load bookmarks', e);
        container.innerHTML = '<p style="color:red;">Error loading bookmarks</p>';
    }
}

async function addToLibrary(mangaId) {
    try {
        const res = await fetch('/api/users/library', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': 'Bearer ' + token
            },
            body: JSON.stringify({ manga_id: mangaId, status: 'reading' })
        });
        if (res.ok) {
            alert("Added to Library");
            userLibrary.add(mangaId);
            loadMangaDetail(mangaId); // Refresh UI
        } else {
            const d = await res.json();
            alert("Failed: " + d.error);
        }
    } catch (e) {
        console.error(e);
    }
}

function leaveDetailView() {
    if (ws) {
        ws.close();
        ws = null;
    }
    hideAllSections();
    document.getElementById('dashboard-section').classList.remove('hidden');
    currentManga = null;
}

// --- READER LOGIC ---
async function loadChapter(index) {
    if (!currentManga || !currentManga.chapters || !currentManga.chapters[index]) return;

    const ch = currentManga.chapters[index];
    currentChapterIndex = index;

    // FIX: Use the same descending logic for the Reader Title
    const chNum = currentManga.chapters.length - index;

    // Render
    document.getElementById('reader-title').innerText = `${currentManga.title} - Chapter ${chNum}`;
    const container = document.getElementById('reader-images');
    container.innerHTML = '<p>Loading images...</p>';

    // Switch View
    document.getElementById('detail-section').classList.add('hidden');
    document.getElementById('chapter-section').classList.remove('hidden');
    window.scrollTo(0, 0);

    // Fetch latest images (from Mangadex if needed)
    try {
        const res = await fetch(`/api/chapters/${ch.id}`);
        const data = await res.json();

        container.innerHTML = ''; // Clear loading

        if (data.images && data.images.length > 0) {
            data.images.forEach(url => {
                const img = document.createElement('img');
                img.src = url;
                // Better styling for reader
                img.style.maxWidth = "100%";
                img.style.height = "auto";
                img.style.display = "block";
                img.style.margin = "0 auto 10px auto";
                container.appendChild(img);
            });
        } else {
            container.innerHTML = '<p>No images available for this chapter.</p>';
        }
    } catch (e) {
        console.error("Failed to load chapter images", e);
        container.innerHTML = '<p>Error loading images.</p>';
    }

    // Update Progress API ONLY IF IN LIBRARY
    if (userLibrary.has(currentManga.id)) {
        try {
            await fetch('/api/users/progress', {
                method: 'PUT',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': 'Bearer ' + token
                },
                body: JSON.stringify({ manga_id: currentManga.id, chapter: chNum })
            });
            console.log(`Progress updated: Ch ${chNum}`);
        } catch (e) {
            console.error("Failed to update progress", e);
        }
    } else {
        console.log("Manga not in library, skipping progress update.");
    }
}

function prevChapter() {
    if (currentManga && currentChapterIndex < currentManga.chapters.length - 1) {
        loadChapter(currentChapterIndex + 1);
    } else {
        alert("This is the first chapter.");
    }
}

function nextChapter() {
    if (currentChapterIndex > 0) {
        loadChapter(currentChapterIndex - 1);
    } else {
        alert("This is the latest chapter.");
    }
}

function leaveChapterView() {
    hideAllSections();
    document.getElementById('detail-section').classList.remove('hidden');
}

// --- RATING LOGIC ---
async function submitRating() {
    if (!currentManga) {
        alert('No manga selected');
        return;
    }

    const ratingSelect = document.getElementById('rating-select');
    const reviewInput = document.getElementById('rating-review');
    const resultDiv = document.getElementById('rating-result');

    const rating = parseInt(ratingSelect.value);
    const review = reviewInput.value.trim();

    if (!rating || rating < 1 || rating > 10) {
        alert('Please select a rating from 1 to 10');
        return;
    }

    try {
        const res = await fetch(`/api/users/manga/${currentManga.id}/rate`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': 'Bearer ' + token
            },
            body: JSON.stringify({ rating: rating, review: review })
        });

        if (res.ok) {
            resultDiv.innerHTML = '<span style="color:green;">✓ Rating submitted successfully!</span>';
            ratingSelect.value = '';
            reviewInput.value = '';
        } else {
            const data = await res.json();
            resultDiv.innerHTML = `<span style="color:red;">Error: ${data.error}</span>`;
        }
    } catch (e) {
        console.error('Failed to submit rating', e);
        resultDiv.innerHTML = '<span style="color:red;">Failed to submit rating</span>';
    }
}

// --- BOOKMARK LOGIC ---
async function bookmarkChapter() {
    if (!currentManga || currentChapterIndex < 0) {
        alert('No chapter selected');
        return;
    }

    const chNum = currentManga.chapters.length - currentChapterIndex;
    const note = prompt('Add a note for this bookmark (optional):', '');

    try {
        const res = await fetch('/api/users/bookmarks', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': 'Bearer ' + token
            },
            body: JSON.stringify({
                manga_id: currentManga.id,
                chapter: chNum,
                note: note || ''
            })
        });

        if (res.ok) {
            alert(`🔖 Bookmarked: ${currentManga.title} - Chapter ${chNum}`);
        } else {
            const data = await res.json();
            alert('Failed to bookmark: ' + data.error);
        }
    } catch (e) {
        console.error('Failed to bookmark chapter', e);
        alert('Failed to bookmark chapter');
    }
}

async function deleteBookmark(bookmarkId) {
    try {
        const res = await fetch(`/api/users/bookmarks/${bookmarkId}`, {
            method: 'DELETE',
            headers: { 'Authorization': 'Bearer ' + token }
        });

        if (res.ok) {
            await loadUserBookmarks(); // Refresh list
        } else {
            alert('Failed to delete bookmark');
        }
    } catch (e) {
        console.error('Failed to delete bookmark', e);
    }
}

// Remove bookmark for the current chapter being viewed
async function removeCurrentBookmark() {
    if (!currentManga || currentChapterIndex < 0) {
        alert('No chapter selected');
        return;
    }

    const chNum = currentManga.chapters.length - currentChapterIndex;

    // First, find the bookmark ID for this manga+chapter
    try {
        const res = await fetch('/api/users/bookmarks', {
            headers: { 'Authorization': 'Bearer ' + token }
        });
        const json = await res.json();

        if (json.data) {
            const bookmark = json.data.find(b => b.manga_id === currentManga.id && b.chapter === chNum);
            if (bookmark) {
                await deleteBookmark(bookmark.id);
                alert(`Bookmark removed for Chapter ${chNum}`);
            } else {
                alert('No bookmark found for this chapter');
            }
        }
    } catch (e) {
        console.error('Failed to remove bookmark', e);
        alert('Failed to remove bookmark');
    }
}

// --- CHAT LOGIC ---
let reconnectTimer = null;
let isIntentionalClose = false;

function connectToChat(roomId, systemMsg, boxId) {
    // Close existing connection if any
    if (ws) {
        // If we are connecting to a NEW room, that's intentional closing of the old one
        isIntentionalClose = true;
        ws.close();
    }

    // Clear timer if exists
    if (reconnectTimer) {
        clearTimeout(reconnectTimer);
        reconnectTimer = null;
    }

    // Clear box only if it's a fresh connection/switch
    if (boxId) {
        document.getElementById(boxId).innerHTML = '';
    }

    initWebSocket(roomId, systemMsg, boxId);
}

function initWebSocket(roomId, systemMsg, boxId) {
    const wsUrl = `ws://${location.hostname}:${location.port || 8080}/chat?username=${currentUser}&manga_id=${roomId}`;
    ws = new WebSocket(wsUrl);
    currentChatBox = boxId; // Track current chat box
    isIntentionalClose = false;

    ws.onopen = () => {
        addMessage(boxId, { type: 'system', message: `Connected to ${systemMsg}`, username: 'System' });
    };

    ws.onmessage = (evt) => {
        const data = JSON.parse(evt.data);
        // Always use the currentChatBox to ensure messages go to the right place
        addMessage(currentChatBox || boxId, data);
    };

    ws.onclose = () => {
        if (!isIntentionalClose) {
            addMessage(boxId, { type: 'system', message: "Disconnected. Reconnecting in 3s...", username: 'System' });
            reconnectTimer = setTimeout(() => {
                initWebSocket(roomId, systemMsg, boxId);
            }, 3000);
        } else {
            addMessage(boxId, { type: 'system', message: "Disconnected.", username: 'System' });
        }
    };
}

function joinManualChat() {
    const room = document.getElementById('room-name').value;
    document.getElementById('manual-chat-interface').classList.remove('hidden');
    connectToChat(room, room, 'manual-chat-box');
}

function sendManualMessage() {
    sendMessage('manual-chat-input');
}

function sendDetailMessage() {
    sendMessage('dt-chat-input');
}

function sendMessage(inputId) {
    const input = document.getElementById(inputId);
    const text = input.value;
    if (!text || !ws) return;
    ws.send(text);
    input.value = '';
}

function addMessage(boxId, data) {
    const box = document.getElementById(boxId);
    if (!box) return;

    const div = document.createElement('div');

    // Determine styling based on type

    if (data.type === 'user_list' || data.type === 'room_list') {
        // RENDER USER OR ROOM LIST
        div.className = 'msg system';
        div.style.background = '#e9ecef';
        div.style.color = '#333';
        div.style.fontSize = '0.9em';

        let html = `<strong>${data.message}</strong><ul>`;
        if (data.users && data.users.length > 0) {
            data.users.forEach(u => html += `<li>${u}</li>`);
        } else {
            html += `<li>None found</li>`;
        }
        html += '</ul>';
        div.innerHTML = html;

    } else if (data.type === 'stats') {
        // RENDER STATS
        div.className = 'msg system';
        div.style.background = '#e9ecef';
        div.style.color = '#333';
        div.style.fontSize = '0.9em';

        let html = `<strong>${data.message}</strong><br/>`;
        if (data.stats) {
            html += `Total Users: ${data.stats.total_users}<br/>`;
            html += `Total Rooms: ${data.stats.total_rooms}<br/>`;
            html += `Details: <ul>`;
            for (const [room, count] of Object.entries(data.stats.room_details)) {
                html += `<li>${room}: ${count}</li>`;
            }
            html += `</ul>`;
        }
        div.innerHTML = html;

    } else if (data.type === 'system' || data.username === 'System') {
        // System messages
        div.className = 'msg system';
        div.style.textAlign = 'center';
        div.style.fontSize = '0.8em';
        div.style.color = '#888';
        div.innerHTML = `<em>${data.message}</em>`;

    } else {
        // NORMAL CHAT
        div.className = 'msg ' + (data.username === currentUser ? 'self' : 'other');
        div.innerHTML = `<strong>${data.username}:</strong> ${data.message}`;
    }

    box.appendChild(div);
    box.scrollTop = box.scrollHeight;
}

// Updates reading progress using gRPC with TCP broadcast for real-time sync
async function updateProgressViaGRPC() {
    if (!currentManga || currentChapterIndex < 0) {
        alert('No chapter selected');
        return;
    }

    const chNum = currentManga.chapters.length - currentChapterIndex;
    const statusDiv = document.getElementById('progress-status');
    const btn = document.getElementById('btn-update-progress');

    // Disable button and show loading
    btn.disabled = true;
    btn.innerText = '📡 Updating...';
    statusDiv.innerHTML = '<span style="color:#666;">Updating progress via gRPC...</span>';

    try {
        const res = await fetch('/api/users/progress', {
            method: 'PUT',
            headers: {
                'Content-Type': 'application/json',
                'Authorization': 'Bearer ' + token
            },
            body: JSON.stringify({ manga_id: currentManga.id, chapter: chNum })
        });

        const data = await res.json();

        if (res.ok) {
            const method = data.method || 'unknown';
            let methodLabel = '';

            switch (method) {
                case 'grpc_direct':
                    methodLabel = '🔌 gRPC Direct (fastest)';
                    break;
                case 'grpc_network':
                    methodLabel = '🌐 gRPC Network';
                    break;
                case 'direct_db':
                    methodLabel = '💾 Direct DB';
                    break;
                default:
                    methodLabel = '✓ Updated';
            }

            statusDiv.innerHTML = `
                <span style="color:green;">
                    ✅ Progress updated to Chapter ${chNum}!<br>
                    <small style="color:#666;">Method: ${methodLabel}</small><br>
                    <small style="color:#888;">📡 TCP broadcast sent to connected clients</small>
                </span>
            `;
        } else {
            statusDiv.innerHTML = `<span style="color:red;">❌ Error: ${data.error || 'Unknown error'}</span>`;
        }
    } catch (e) {
        console.error('Failed to update progress via gRPC', e);
        statusDiv.innerHTML = '<span style="color:red;">❌ Failed to update progress</span>';
    } finally {
        btn.disabled = false;
        btn.innerText = '📡 Update Progress';
    }
}

// Initialize
checkAuth();
