document.addEventListener('click', async (e) => {
    const button = e.target.closest('.copy-code-button');
    
    if (!button) return;

    e.preventDefault();

    const container = button.closest('.code-container');
    if (!container) return;
    
    const codeElement = container.querySelector('code');
    if (!codeElement) return;
    
    try {
        await navigator.clipboard.writeText(codeElement.innerText);
        
        button.src = '/static/assets/copy/copied.svg';
        
        setTimeout(() => {
            button.src = '/static/assets/copy/copy.svg';
        }, 1500);
        
    } catch (err) {
        console.error('Failed to copy text: ', err);
    }
});

document.addEventListener('click', (e) => {
    const button = e.target.closest('.category-button');
    if (!button) return;

    e.preventDefault();

    const categoryList = button.nextElementSibling;
    if (!categoryList) return;

    categoryList.classList.toggle('hidden'); 
    const isHidden = window.getComputedStyle(categoryList).display === 'none';

    const chevronImage = button.querySelector('img.chevron');
    if (chevronImage) {
        chevronImage.classList.toggle('rotated', isHidden);
    }

    const categoryId = button.dataset.categoryId;
    if (categoryId) {
        if (isHidden) {
            localStorage.setItem(`category_closed${categoryId}`, 'true');
        } else {
            localStorage.removeItem(`category_closed${categoryId}`);
        }
    }
});

function setWikiSidebarOpen(open) {
    const sidebar = document.getElementById('wiki-sidebar');
    const backdrop = document.getElementById('sidebar-backdrop');
    const toggleBtn = document.querySelector('.mobile-sidebar-toggle');

    if (sidebar) sidebar.classList.toggle('open', open);
    if (backdrop) backdrop.classList.toggle('active', open);
    if (toggleBtn) toggleBtn.classList.toggle('open', open);
}

function toggleWikiSidebar() {
    const sidebar = document.getElementById('wiki-sidebar');
    if (!sidebar) return;
    setWikiSidebarOpen(!sidebar.classList.contains('open'));
}

document.addEventListener('click', (e) => {
    if (e.target.closest('.mobile-sidebar-toggle')) {
        e.preventDefault();
        toggleWikiSidebar();
        return;
    }

    if (e.target.id === 'sidebar-backdrop') {
        setWikiSidebarOpen(false);
    }
});

async function updateMemberInfo() {
  const container = document.querySelector(".member-info[data-invite-code]");
  if (!container) return;

  const code = container.dataset.inviteCode?.trim();
  if (!code) return;

  const onlineEl = container.querySelector("[data-online-count]");
  const memberEl = container.querySelector("[data-member-count]");

  try {
    const res = await fetch(
      `https://discord.com/api/v10/invites/${encodeURIComponent(code)}?with_counts=true`,
      { cache: "no-store" }
    );
    if (!res.ok) return;

    const data = await res.json();
    if (typeof data.approximate_presence_count === "number" && onlineEl) {
      onlineEl.textContent = `${data.approximate_presence_count} Online`;
    }
    if (typeof data.approximate_member_count === "number" && memberEl) {
      memberEl.textContent = `${data.approximate_member_count} Members`;
    }
  } catch (err) {
    console.error("Failed to fetch invite counts:", err);
  }
}

if (document.readyState === "loading") {
  document.addEventListener("DOMContentLoaded", updateMemberInfo, { once: true });
} else {
  updateMemberInfo();
}

document.addEventListener("htmx:afterSettle", updateMemberInfo);