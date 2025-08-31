document.addEventListener('DOMContentLoaded', function() {
    const uploadForm = document.getElementById('uploadForm');
    const detailsForm = document.getElementById('detailsForm');
    const uploadResult = document.getElementById('uploadResult');
    const portfolioOutput = document.getElementById('portfolioOutput');
    
    let uploadedResumeContent = '';

    // File upload handling with automatic portfolio generation
    uploadForm.addEventListener('submit', async function(e) {
        e.preventDefault();

        const fileInput = document.getElementById('resumeFile');
        const file = fileInput.files[0];
        
        if (!file) {
            showUploadResult('Please select a file to upload.', 'error');
            return;
        }

        // Validate file type
        const allowedTypes = ['application/pdf', 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'];
        if (!allowedTypes.includes(file.type)) {
            showUploadResult('Please upload a PDF or Word document.', 'error');
            return;
        }

        // Show loading state
        showUploadResult('Uploading and processing your resume...', 'loading');

        const formData = new FormData();
        formData.append('resume', file);

        try {
            const response = await fetch('/upload', {
                method: 'POST',
                body: formData
            });

            const result = await response.json();

            if (result.success) {
                uploadedResumeContent = result.content;
                showUploadResult(`
                    <h3>✅ Resume Uploaded Successfully!</h3>
                    <p>${result.message}</p>
                    <p><strong>File:</strong> ${result.filename}</p>
                    <p>Your resume has been parsed and enhanced. Now generating your portfolio...</p>
                `, 'success');
                
                // Pre-fill form with extracted content
                prefillFormWithResumeContent(result.content);
                
                // Automatically generate portfolio after successful upload
                await generatePortfolioFromResume(result.content);
            } else {
                showUploadResult(`
                    <h3>❌ Upload Failed</h3>
                    <p>${result.message || 'Failed to upload resume. Please try again.'}</p>
                `, 'error');
            }
        } catch (error) {
            console.error('Error:', error);
            showUploadResult(`
                <h3>❌ Upload Error</h3>
                <p>Failed to connect to server. Please check your connection and try again.</p>
            `, 'error');
        }
    });

    // Function to generate portfolio from resume content
    async function generatePortfolioFromResume(resumeContent) {
        // Show loading state with progress bar
        portfolioOutput.innerHTML = `
            <div class="loading">
                <div class="loading-spinner"></div>
                <p>🤖 AI is analyzing your resume and generating portfolio...</p>
                <div class="progress-container">
                    <div class="progress-bar" id="progressBar"></div>
                </div>
                <p id="progressMessage">Starting AI generation...</p>
            </div>
        `;
        portfolioOutput.classList.add('show');

        // Extract basic information from resume content
        const extractedData = extractDataFromResume(resumeContent);

        // Prepare data for portfolio generation
        const data = {
            profession: extractedData.profession || 'Professional',
            name: extractedData.name || 'Your Name',
            dob: extractedData.dob || '',
            gender: extractedData.gender || '',
            nationality: extractedData.nationality || '',
            address: extractedData.address || '',
            email: extractedData.email || '',
            phone: extractedData.phone || '',
            education: extractedData.education || '',
            skills: extractedData.skills || '',
            projects: extractedData.projects || '',
            resumeContent: resumeContent,
            theme: 'dark' // Default to dark theme
        };

        try {
            // Use fetch with streaming for SSE-like experience
            const response = await fetch('/generate', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
            body: JSON.stringify(data)
        });

            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }

        const reader = response.body.getReader();
        const decoder = new TextDecoder();

        while (true) {
            const { done, value } = await reader.read();
            if (done) break;

                const chunk = decoder.decode(value);
                const lines = chunk.split('\n');

                for (const line of lines) {
                    if (line.startsWith('data: ')) {
                        try {
                            const data = JSON.parse(line.slice(6));
                            
                            if (data.error) {
                                portfolioOutput.innerHTML = `
                                    <div class="error-message">
                                        <h3>❌ Generation Failed</h3>
                                        <p>${data.error}</p>
                                    </div>
                                `;
                                return;
                            }

                            if (data.progress !== undefined) {
                                updateProgress(data.progress, data.message);
                            }

                            if (data.complete) {
                                portfolioOutput.innerHTML = `
                                    <div class="success-message">
                                        <h3>🎉 Portfolio Generated Successfully!</h3>
                                        <p>${data.message}</p>
                                        <p>Your AI-powered portfolio is ready to showcase your professional journey.</p>
                                        <div class="portfolio-actions">
                                            <a href="${data.portfolioUrl}" target="_blank" class="portfolio-link">
                                                🎨 View Your Portfolio
                                            </a>
                                            <a href="${data.portfolioUrl}" download class="portfolio-link">
                                                💾 Download Portfolio
                                            </a>
                                            <button onclick="window.print()" class="portfolio-link print-btn">
                                                🖨️ Print Portfolio
                                            </button>
                                        </div>
                                    </div>
                                `;
                                return;
                            }
                        } catch (e) {
                            console.error('Error parsing SSE data:', e);
                        }
                    }
                }
            }
        } catch (error) {
            console.error('Error:', error);
            portfolioOutput.innerHTML = `
                <div class="error-message">
                    <h3>❌ Generation Error</h3>
                    <p>Failed to generate portfolio. Please try again.</p>
                </div>
            `;
        }
    }

    // Function to extract data from resume content
    function extractDataFromResume(content) {
        const extracted = {};
        
        // Extract name
        const nameMatch = content.match(/(?:name|full name|fullname)[:\s]+([a-zA-Z\s]+)/i);
        if (nameMatch) {
            extracted.name = nameMatch[1].trim();
        }

        // Extract email
        const emailMatch = content.match(/[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}/);
        if (emailMatch) {
            extracted.email = emailMatch[0];
        }

        // Extract phone
        const phoneMatch = content.match(/(?:phone|mobile|tel)[:\s]*([+\d\s\-\(\)]+)/i);
        if (phoneMatch) {
            extracted.phone = phoneMatch[1].trim();
        }

        // Extract skills
        const skillsMatch = content.match(/(?:skills|technical skills|technologies)[:\s]+([^.\n]+)/i);
        if (skillsMatch) {
            extracted.skills = skillsMatch[1].trim();
        }

        // Extract education
        const educationMatch = content.match(/(?:education|academic|degree)[:\s]+([^.\n]+)/i);
        if (educationMatch) {
            extracted.education = educationMatch[1].trim();
        }

        // Extract profession/job title
        const professionMatch = content.match(/(?:title|position|role|profession)[:\s]+([a-zA-Z\s]+)/i);
        if (professionMatch) {
            extracted.profession = professionMatch[1].trim();
        }

        // Extract projects
        const projectsMatch = content.match(/(?:projects|experience|work)[:\s]+([^.\n]+)/i);
        if (projectsMatch) {
            extracted.projects = projectsMatch[1].trim();
        }

        return extracted;
    }

    // Portfolio generation handling with SSE (for manual form)
    detailsForm.addEventListener('submit', async function(e) {
        e.preventDefault();
        
        console.log('Manual form submission started');
        
        // Validate required fields
        const formData = new FormData(detailsForm);
        const profession = formData.get('profession');
        const name = formData.get('name');
        const email = formData.get('email');
        
        if (!profession || !name || !email) {
            portfolioOutput.innerHTML = `
                <div class="error-message">
                    <h3>❌ Missing Required Fields</h3>
                    <p>Please fill in all required fields: Profession, Name, and Email.</p>
                </div>
            `;
            portfolioOutput.classList.add('show');
            return;
        }
        
        // Show loading state with progress bar
        portfolioOutput.innerHTML = `
            <div class="loading">
                <div class="loading-spinner"></div>
                <p>🤖 AI is initializing...</p>
                <div class="progress-container">
                    <div class="progress-bar" id="progressBar"></div>
                </div>
                <p id="progressMessage">Starting AI generation...</p>
            </div>
        `;
        portfolioOutput.classList.add('show');

        // Collect form data
        const data = {
            profession: profession,
            name: name,
            dob: formData.get('dob'),
            gender: formData.get('gender'),
            nationality: formData.get('nationality'),
            address: formData.get('address'),
            email: email,
            phone: formData.get('phone'),
            education: formData.get('education'),
            skills: formData.get('skills'),
            projects: formData.get('projects'),
            resumeContent: uploadedResumeContent,
            theme: formData.get('theme') || 'dark'
        };
        
        console.log('Form data prepared:', data);

        try {
            console.log('Sending manual form request to /generate endpoint');
            
            // Use fetch with streaming for SSE-like experience
            const response = await fetch('/generate', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify(data)
            });

            console.log('Manual form response received:', response.status, response.statusText);

            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status} - ${response.statusText}`);
            }

            const reader = response.body.getReader();
            const decoder = new TextDecoder();

            while (true) {
                const { done, value } = await reader.read();
                if (done) break;

                const chunk = decoder.decode(value);
                const lines = chunk.split('\n');

                for (const line of lines) {
                    if (line.startsWith('data: ')) {
                        try {
                            const data = JSON.parse(line.slice(6));
                            
                            if (data.error) {
                                portfolioOutput.innerHTML = `
                                    <div class="error-message">
                                        <h3>❌ Generation Failed</h3>
                                        <p>${data.error}</p>
                                    </div>
                                `;
                                return;
                            }

                            if (data.progress !== undefined) {
                                updateProgress(data.progress, data.message);
                            }

                            if (data.complete) {
                                portfolioOutput.innerHTML = `
                                    <div class="success-message">
                                        <h3>🎉 Portfolio Generated Successfully!</h3>
                                        <p>${data.message}</p>
                                        <p>Your AI-powered portfolio is ready to showcase your professional journey.</p>
                                        <div class="portfolio-actions">
                                            <a href="${data.portfolioUrl}" target="_blank" class="portfolio-link">
                                                🎨 View Your Portfolio
                                            </a>
                                            <a href="${data.portfolioUrl}" download class="portfolio-link">
                                                💾 Download Portfolio
                                            </a>
                                            <button onclick="window.print()" class="portfolio-link print-btn">
                                                🖨️ Print Portfolio
                                            </button>
                                        </div>
                                    </div>
                                `;
                                return;
                            }
                        } catch (e) {
                            console.error('Error parsing SSE data:', e);
                        }
                    }
                }
            }
        } catch (error) {
            console.error('Error:', error);
            portfolioOutput.innerHTML = `
                <div class="error-message">
                    <h3>❌ Connection Error</h3>
                    <p>Failed to connect to server. Please check your connection and try again.</p>
                </div>
            `;
        }
    });

    // File input change handler
    document.getElementById('resumeFile').addEventListener('change', function(e) {
        const file = e.target.files[0];
        if (file) {
            const fileLabel = document.querySelector('.file-text');
            fileLabel.textContent = `Selected: ${file.name}`;
            
            // Update file icon
            const fileIcon = document.querySelector('.file-icon');
            if (file.type === 'application/pdf') {
                fileIcon.textContent = '📄';
            } else if (file.type === 'application/vnd.openxmlformats-officedocument.wordprocessingml.document') {
                fileIcon.textContent = '📝';
            }
        }
    });

    // Theme selection handler
    document.querySelectorAll('input[name="theme"]').forEach(radio => {
        radio.addEventListener('change', function() {
            // Add visual feedback for theme selection
            document.querySelectorAll('.theme-preview').forEach(preview => {
                preview.style.transform = 'scale(1)';
            });
            if (this.checked) {
                this.nextElementSibling.style.transform = 'scale(1.05)';
        }
    });
});

    // Helper functions
    function showUploadResult(message, type) {
        uploadResult.innerHTML = message;
        uploadResult.className = type;
        uploadResult.style.display = 'block';
    }

    function updateProgress(progress, message) {
        const progressBar = document.getElementById('progressBar');
        const progressMessage = document.getElementById('progressMessage');
        
        if (progressBar) {
            progressBar.style.width = progress + '%';
        }
        
        if (progressMessage) {
            progressMessage.textContent = message;
        }
    }

    function prefillFormWithResumeContent(content) {
        // Simple content parsing to pre-fill form fields
        const lines = content.split('\n').map(line => line.trim()).filter(line => line);
        
        // Try to extract name from content
        const nameMatch = content.match(/(?:name|full name|fullname)[:\s]+([a-zA-Z\s]+)/i);
        if (nameMatch && !document.querySelector('input[name="name"]').value) {
            document.querySelector('input[name="name"]').value = nameMatch[1].trim();
        }

        // Try to extract email
        const emailMatch = content.match(/[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}/);
        if (emailMatch && !document.querySelector('input[name="email"]').value) {
            document.querySelector('input[name="email"]').value = emailMatch[0];
        }

        // Try to extract phone
        const phoneMatch = content.match(/(?:phone|mobile|tel)[:\s]*([+\d\s\-\(\)]+)/i);
        if (phoneMatch && !document.querySelector('input[name="phone"]').value) {
            document.querySelector('input[name="phone"]').value = phoneMatch[1].trim();
        }

        // Try to extract skills
        const skillsMatch = content.match(/(?:skills|technical skills|technologies)[:\s]+([^.\n]+)/i);
        if (skillsMatch && !document.querySelector('textarea[name="skills"]').value) {
            document.querySelector('textarea[name="skills"]').value = skillsMatch[1].trim();
        }

        // Try to extract education
        const educationMatch = content.match(/(?:education|academic|degree)[:\s]+([^.\n]+)/i);
        if (educationMatch && !document.querySelector('textarea[name="education"]').value) {
            document.querySelector('textarea[name="education"]').value = educationMatch[1].trim();
        }
    }

    // Smooth scrolling for anchor links
    document.querySelectorAll('a[href^="#"]').forEach(anchor => {
        anchor.addEventListener('click', function (e) {
            e.preventDefault();
            const target = document.querySelector(this.getAttribute('href'));
            if (target) {
                target.scrollIntoView({
                    behavior: 'smooth',
                    block: 'start'
                });
            }
        });
    });

    // Add some interactive effects
    document.querySelectorAll('.file-label, .upload-btn, .generate-btn').forEach(element => {
        element.addEventListener('mouseenter', function() {
            this.style.transform = 'translateY(-2px)';
        });
        
        element.addEventListener('mouseleave', function() {
            this.style.transform = 'translateY(0)';
        });
    });

    // Print functionality
    window.printPortfolio = function() {
        window.print();
    };
    
    // Global manual portfolio generation function
    window.generatePortfolio = function() {
        console.log('Global generatePortfolio function called');
        // Trigger the form submission
        const form = document.getElementById('detailsForm');
        if (form) {
            form.dispatchEvent(new Event('submit'));
        }
    };
});

// Global print function
window.printPortfolio = function() {
    window.print();
};

// Global manual portfolio generation function
window.generatePortfolio = function() {
    console.log('Global generatePortfolio function called');
    // Trigger the form submission
    const form = document.getElementById('detailsForm');
    if (form) {
        form.dispatchEvent(new Event('submit'));
    }
};
  