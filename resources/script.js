// GTTP Server - Interactive Features

document.addEventListener('DOMContentLoaded', function() {
    console.log('🚀 GTTP Server JavaScript loaded');

    // Initialize all features
    initNavigation();
    initQueryParamDisplay();
    initFormEnhancements();
    initPageAnimations();
    initServerStatus();
    initThemeToggle();
});

// Navigation highlighting
function initNavigation() {
    const currentPath = window.location.pathname;
    const navLinks = document.querySelectorAll('nav a');

    navLinks.forEach(link => {
        const linkPath = new URL(link.href).pathname;
        if (linkPath === currentPath) {
            link.classList.add('active');
        }

        // Add click animation
        link.addEventListener('click', function(e) {
            this.style.transform = 'scale(0.95)';
            setTimeout(() => {
                this.style.transform = '';
            }, 100);
        });
    });
}

// Display current query parameters
function initQueryParamDisplay() {
    const urlParams = new URLSearchParams(window.location.search);

    if (urlParams.toString()) {
        const paramDisplay = createQueryParamDisplay(urlParams);
        const h1 = document.querySelector('h1');
        if (h1) {
            h1.insertAdjacentElement('afterend', paramDisplay);
        }
    }
}

function createQueryParamDisplay(urlParams) {
    const paramDiv = document.createElement('div');
    paramDiv.className = 'alert alert-success fade-in';
    paramDiv.innerHTML = `
        <strong>📡 Current Query Parameters:</strong><br>
        ${Array.from(urlParams.entries())
            .map(([key, value]) => `<code>${escapeHtml(key)} = ${escapeHtml(value)}</code>`)
            .join('<br>')}
    `;
    return paramDiv;
}

// Form enhancements
function initFormEnhancements() {
    const forms = document.querySelectorAll('form');

    forms.forEach(form => {
        // Add loading state to submit buttons
        const submitBtn = form.querySelector('button[type="submit"]');
        if (submitBtn) {
            form.addEventListener('submit', function(e) {
                submitBtn.innerHTML = '<span class="loading"></span> Processing...';
                submitBtn.disabled = true;

                // Re-enable after 2 seconds (since it's a GET request)
                setTimeout(() => {
                    submitBtn.innerHTML = submitBtn.dataset.originalText || 'Send Message (via GET)';
                    submitBtn.disabled = false;
                }, 2000);
            });

            // Store original text
            submitBtn.dataset.originalText = submitBtn.textContent;
        }

        // Auto-resize textareas
        const textareas = form.querySelectorAll('textarea');
        textareas.forEach(textarea => {
            textarea.addEventListener('input', function() {
                this.style.height = 'auto';
                this.style.height = this.scrollHeight + 'px';
            });
        });

        // Real-time form validation
        const inputs = form.querySelectorAll('input, textarea');
        inputs.forEach(input => {
            input.addEventListener('blur', validateField);
            input.addEventListener('input', clearValidation);
        });
    });
}

function validateField(e) {
    const field = e.target;
    const value = field.value.trim();

    // Remove existing validation
    clearValidation(e);

    let isValid = true;
    let message = '';

    if (field.hasAttribute('required') && !value) {
        isValid = false;
        message = 'This field is required';
    } else if (field.type === 'email' && value && !isValidEmail(value)) {
        isValid = false;
        message = 'Please enter a valid email address';
    }

    if (!isValid) {
        showFieldError(field, message);
    }
}

function clearValidation(e) {
    const field = e.target;
    const errorElement = field.parentNode.querySelector('.field-error');
    if (errorElement) {
        errorElement.remove();
    }
    field.style.borderColor = '';
}

function showFieldError(field, message) {
    field.style.borderColor = '#dc3545';

    const errorDiv = document.createElement('div');
    errorDiv.className = 'field-error';
    errorDiv.style.cssText = 'color: #dc3545; font-size: 12px; margin-top: 5px;';
    errorDiv.textContent = message;

    field.parentNode.appendChild(errorDiv);
}

function isValidEmail(email) {
    return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email);
}

// Page animations
function initPageAnimations() {
    // Add fade-in to main content
    const body = document.body;
    body.classList.add('fade-in');

    // Animate tech stack items on scroll
    const techItems = document.querySelectorAll('.tech-item');
    if (techItems.length > 0) {
        const observer = new IntersectionObserver((entries) => {
            entries.forEach(entry => {
                if (entry.isIntersecting) {
                    entry.target.style.animation = 'fadeIn 0.6s ease-in forwards';
                }
            });
        });

        techItems.forEach(item => observer.observe(item));
    }

    // Add click animations to URL examples
    const urlLinks = document.querySelectorAll('.url-examples a');
    urlLinks.forEach(link => {
        link.addEventListener('click', function(e) {
            this.style.transform = 'translateX(10px)';
            setTimeout(() => {
                this.style.transform = '';
            }, 200);
        });
    });
}

// Server status checker
function initServerStatus() {
    const statusIndicator = createServerStatusIndicator();
    document.body.appendChild(statusIndicator);

    // Check server status periodically
    setInterval(checkServerStatus, 30000); // Every 30 seconds
    checkServerStatus(); // Initial check
}

function createServerStatusIndicator() {
    const indicator = document.createElement('div');
    indicator.id = 'server-status';
    indicator.style.cssText = `
        position: fixed;
        top: 20px;
        right: 20px;
        padding: 8px 12px;
        border-radius: 20px;
        font-size: 12px;
        font-weight: bold;
        z-index: 1000;
        transition: all 0.3s ease;
    `;
    return indicator;
}

function checkServerStatus() {
    const indicator = document.getElementById('server-status');
    if (!indicator) return;

    fetch('/style.css', { method: 'HEAD' })
        .then(response => {
            if (response.ok) {
                indicator.textContent = '🟢 Server Online';
                indicator.style.backgroundColor = '#d4edda';
                indicator.style.color = '#155724';
            } else {
                throw new Error('Server error');
            }
        })
        .catch(() => {
            indicator.textContent = '🔴 Server Offline';
            indicator.style.backgroundColor = '#f8d7da';
            indicator.style.color = '#721c24';
        });
}

// Theme toggle functionality
function initThemeToggle() {
    const toggleButton = createThemeToggle();
    const nav = document.querySelector('nav');
    if (nav) {
        nav.appendChild(toggleButton);
    }
}

function createThemeToggle() {
    const button = document.createElement('button');
    button.innerHTML = '🌙';
    button.title = 'Toggle Dark Mode';
    button.style.cssText = `
        background: none;
        border: none;
        font-size: 20px;
        cursor: pointer;
        padding: 5px;
        border-radius: 4px;
        float: right;
    `;

    button.addEventListener('click', toggleTheme);

    // Check for saved theme preference
    const savedTheme = localStorage.getItem('gttp-theme');
    if (savedTheme === 'dark') {
        applyDarkTheme();
        button.innerHTML = '☀️';
    }

    return button;
}

function toggleTheme() {
    const body = document.body;
    const button = document.querySelector('[title="Toggle Dark Mode"]');

    if (body.classList.contains('dark-theme')) {
        body.classList.remove('dark-theme');
        button.innerHTML = '🌙';
        localStorage.setItem('gttp-theme', 'light');
    } else {
        applyDarkTheme();
        button.innerHTML = '☀️';
        localStorage.setItem('gttp-theme', 'dark');
    }
}

function applyDarkTheme() {
    const body = document.body;
    body.classList.add('dark-theme');

    // Add dark theme styles if not already added
    if (!document.getElementById('dark-theme-styles')) {
        const darkStyles = document.createElement('style');
        darkStyles.id = 'dark-theme-styles';
        darkStyles.textContent = `
            .dark-theme {
                background-color: #1a1a1a !important;
                color: #e0e0e0 !important;
            }
            .dark-theme nav {
                background: #2d3748 !important;
            }
            .dark-theme nav a {
                color: #e0e0e0 !important;
            }
            .dark-theme nav a:hover {
                background-color: #4a5568 !important;
            }
            .dark-theme .highlight,
            .dark-theme .demo-section {
                background: #2d3748 !important;
                color: #e0e0e0 !important;
            }
            .dark-theme .url-examples {
                background: #2d3748 !important;
            }
            .dark-theme .url-examples a {
                background: #4a5568 !important;
                color: #e0e0e0 !important;
            }
            .dark-theme input,
            .dark-theme textarea {
                background: #2d3748 !important;
                color: #e0e0e0 !important;
                border-color: #4a5568 !important;
            }
        `;
        document.head.appendChild(darkStyles);
    }
}

// Utility functions
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// Add some fun Easter eggs
document.addEventListener('keydown', function(e) {
    // Konami code: ↑↑↓↓←→←→BA
    const konamiCode = [38, 38, 40, 40, 37, 39, 37, 39, 66, 65];
    window.konamiSequence = window.konamiSequence || [];
    window.konamiSequence.push(e.keyCode);

    if (window.konamiSequence.length > konamiCode.length) {
        window.konamiSequence.shift();
    }

    if (window.konamiSequence.join(',') === konamiCode.join(',')) {
        activateEasterEgg();
    }
});

function activateEasterEgg() {
    const style = document.createElement('style');
    style.textContent = `
        body * {
            animation: rainbow 2s infinite !important;
        }
        @keyframes rainbow {
            0% { filter: hue-rotate(0deg); }
            100% { filter: hue-rotate(360deg); }
        }
    `;
    document.head.appendChild(style);

    setTimeout(() => {
        document.head.removeChild(style);
    }, 5000);

    console.log('🌈 Easter egg activated! GTTP Server says hello!');
}