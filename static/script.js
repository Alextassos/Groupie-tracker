document.addEventListener('DOMContentLoaded', () => {
    // === 1. Υπάρχον Logic για Φίλτρα & Search (Main Page) ===
    const searchInput = document.getElementById('search2');
    const locationInput = document.getElementById('location-filter');
    const startYear = document.getElementById('start-year');
    const untilYear = document.getElementById('until-year');
    const albumMin = document.getElementById('album-min');
    const albumMax = document.getElementById('album-max');
    
    if (searchInput) {
        const valStart = document.getElementById('val-start');
        const valUntil = document.getElementById('val-until');
        const valAlbumMin = document.getElementById('val-album-min');
        const valAlbumMax = document.getElementById('val-album-max');
        const memberChecks = document.querySelectorAll('.member-check');
        const artistCards = document.querySelectorAll('.card-link');

        const updateLabels = () => {
            if(valStart) valStart.textContent = startYear.value;
            if(valUntil) valUntil.textContent = untilYear.value;
            if(valAlbumMin) valAlbumMin.textContent = albumMin.value;
            if(valAlbumMax) valAlbumMax.textContent = albumMax.value;
        };

        const saveFilters = () => {
            const filters = {
                search: searchInput.value,
                location: locationInput.value,
                startYear: startYear.value,
                untilYear: untilYear.value,
                albumMin: albumMin.value,
                albumMax: albumMax.value,
                members: Array.from(document.querySelectorAll('.member-check:checked')).map(c => c.value)
            };
            localStorage.setItem('groupieFilters', JSON.stringify(filters));
        };

        const loadFilters = () => {
            const saved = localStorage.getItem('groupieFilters');
            if (!saved) return;
            const f = JSON.parse(saved);
            searchInput.value = f.search || '';
            locationInput.value = f.location || '';
            startYear.value = f.startYear || 1950;
            untilYear.value = f.untilYear || 2026;
            albumMin.value = f.albumMin || 1950;
            albumMax.value = f.albumMax || 2026;
            memberChecks.forEach(cb => {
                cb.checked = f.members.includes(cb.value);
            });
        };

        const filterAll = () => {
            const query = searchInput.value.toLowerCase();
            const locQuery = locationInput.value.toLowerCase();
            const selectedMembers = Array.from(document.querySelectorAll('.member-check:checked')).map(c => parseInt(c.value));

            artistCards.forEach(card => {
                const inner = card.querySelector('.cards');
                const searchStr = inner.getAttribute('data-search').toLowerCase();
                const matchText = searchStr.includes(query) && (locQuery === '' || searchStr.includes(locQuery));
                const cYear = parseInt(inner.querySelector('.c-year').textContent);
                const matchCreation = cYear >= startYear.value && cYear <= untilYear.value;
                const aDateText = inner.querySelector('.a-date').textContent;
                const aYear = parseInt(aDateText.split('-').pop()); 
                const matchAlbum = aYear >= albumMin.value && aYear <= albumMax.value;
                const mCount = inner.querySelectorAll('.m-list li').length;
                const matchMembers = selectedMembers.length === 0 || selectedMembers.includes(mCount);
                card.style.display = (matchText && matchCreation && matchAlbum && matchMembers) ? "block" : "none";
            });
        };

        [startYear, untilYear, albumMin, albumMax].forEach(s => {
            s.addEventListener('input', () => { updateLabels(); filterAll(); saveFilters(); });
        });
        searchInput.addEventListener('input', () => { filterAll(); saveFilters(); });
        locationInput.addEventListener('input', () => { filterAll(); saveFilters(); });
        memberChecks.forEach(cb => cb.addEventListener('change', () => { filterAll(); saveFilters(); }));

        document.getElementById('clear-filters').addEventListener('click', () => {
            localStorage.removeItem('groupieFilters');
            searchInput.value = ''; locationInput.value = '';
            startYear.value = 1950; untilYear.value = 2024;
            albumMin.value = 1950; albumMax.value = 2024;
            memberChecks.forEach(cb => cb.checked = false);
            updateLabels(); filterAll();
        });

        loadFilters();
        updateLabels();
        filterAll();
    }

    // === 2. MODAL LOGIC ===
    const btnAbout = document.getElementById("about");
    const modalAbout = document.getElementById("aboutModal");
    const closeBtn = document.querySelector(".close-btn");

    if (btnAbout && modalAbout) {
        btnAbout.addEventListener('click', () => { modalAbout.style.display = "block"; });
        closeBtn.addEventListener('click', () => { modalAbout.style.display = "none"; });
        window.addEventListener('click', (e) => { if (e.target == modalAbout) modalAbout.style.display = "none"; });
    }

    // === 3. ΑΝΑΒΑΘΜΙΣΜΕΝΟ 3D TOGGLE LOGIC & GEOLOCALIZATION (Details Page) ===
    const toggleBtn = document.getElementById('toggle-concerts');
    const concertGrid = document.getElementById('concerts-grid');
    const mapContainer = document.getElementById('map');
    
    let mapInitialized = false;
    let mapInstance = null;

    if (toggleBtn && concertGrid && mapContainer) {
        toggleBtn.addEventListener('click', function() {
            concertGrid.classList.toggle('expanded-stack');
            
            if (concertGrid.classList.contains('expanded-stack')) {
                this.textContent = 'Hide Locations ✖';
                this.style.borderColor = '#ff0055'; 
                this.style.color = '#ff0055';
                this.style.background = 'rgba(255, 0, 85, 0.05)';
                
                // Εμφάνιση του map container στο UI
                mapContainer.style.display = 'block';
                
                // Αρχικοποίηση του χάρτη μόνο κατά το πρώτο click (Lazy Loading)
                if (!mapInitialized) {
                    initGroupieMap();
                    mapInitialized = true;
                }
            } else {
                this.textContent = 'Show Concerts';
                this.style.borderColor = 'rgba(255, 255, 255, 0.15)';
                this.style.color = 'rgba(255, 255, 255, 0.7)';
                this.style.background = 'transparent';
                
                // Απόκρυψη του map container
                mapContainer.style.display = 'none';
            }
        });
    }

    function initGroupieMap() {
        // Δημιουργία χάρτη Leaflet με αρχικό view στον κόσμο
        mapInstance = L.map('map').setView([25, 0], 2);

        // Φόρτωση και προσθήκη των δωρεάν OpenStreetMap tiles
        L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
            attribution: '© OpenStreetMap contributors'
        }).addTo(mapInstance);

        // Εντοπισμός όλων των location cards που έγιναν render από τη Go
        const locationCards = document.querySelectorAll('.location-card');
        
        locationCards.forEach(card => {
            const rawLocation = card.getAttribute('data-location');
            if (!rawLocation) return;
            
            // Καθαρισμός string (π.χ. "mainz-germany" -> "mainz germany") για βέλτιστο geocoding
            const cleanLocation = rawLocation.replace(/-/g, ' ').replace(/_/g, ' ');

            // Κλήση στο OpenStreetMap Geocoding API (Nominatim)
            fetch(`https://nominatim.openstreetmap.org/search?format=json&q=${encodeURIComponent(cleanLocation)}`)
                .then(response => response.json())
                .then(data => {
                    if (data && data.length > 0) {
                        const latitude = parseFloat(data[0].lat);
                        const longitude = parseFloat(data[0].lon);
                        
                        // Δημιουργία marker και popup πάνω στον χάρτη
                        L.marker([latitude, longitude])
                            .addTo(mapInstance)
                            .bindPopup(`<b>${cleanLocation.toUpperCase()}</b><br>Concert Venue`);
                    }
                })
                .catch(error => {
                    console.error(`Geocoding failed for location: ${cleanLocation}`, error);
                });
        });
        
        // Διόρθωση των διαστάσεων του Leaflet επειδή ξεκινάει από display: none
        setTimeout(() => {
            if (mapInstance) {
                mapInstance.invalidateSize();
            }
        }, 350);
    }
});