import { useState,type FormEvent } from "react";

type Project = {
    id:number;
    name:string;
    description:string;
};

function Dashboard(){
    const [projects,setProjects] = useState<Project[]>([]);
    const [showForm,setShowForm] = useState(false);
    const [projectName,setProjectName] =useState("");
    const [description,setDescription] = useState("");

    function handleProjectCreate(e:FormEvent<HTMLFormElement>){
        e.preventDefault();

        const newProject:Project = {
            id:Date.now(),
            name:projectName.trim(),
            description:description.trim(),
        };

        setProjects((currentProj) =>[
            ...currentProj,
            newProject,
        ]);

        setProjectName("")
        setDescription("")
        setShowForm(false)
    }

    return(
        <main className="dash-page">
            <header className="dash-header">
                <a href="/" className="dash-logo">
                 <img src="/assets/tasktrail.svg" alt="Tasktrail"/>
                </a>

                <div className="acc-info">
                    <div className="acc-details">
                        <span className="acc-name">name</span>
                        <span className="acc-label">personal account</span>
                    </div>

                    <button type="button" className="profile-pic" aria-label="open acc profile">Tt</button>
                </div>
            </header>

            <section className="dash-cont">
                <div className="dash-welcome">
                    <p className="dash-eye">your workspace</p>
                    <h1>welcome back</h1>
                    <p className="dash-sub">organise your ideas and rack the progress</p>
                </div>

                <button type="button" className="add-projBtn" onClick={()=> setShowForm(true)}>
                    <span aria-hidden="true">+</span>
                </button>

                <section className="proj-section">
                    <div className="proj-heading">
                        <h2>your projects</h2>
                        <span>{projects.length} projects</span>
                    </div>
                    
                    {projects.length == 0 ? (
                        <div className="empty-proj">
                            <div className="empty-projIcon">+</div>
                            <h3>nothing here yet</h3>
                            <p>create your first project on Tasktrail</p>
                            <button type="button" className="empty-createBtn" 
                              onClick={()=>setShowForm(true)}>create
                            </button>
                        </div>):(
                            <div className="project-grid">
                                {projects.map((project)=>(
                                    <article className="proj-card" key={project.id}>
                                        <div className="proj-cardH">
                                         <div className="proj-symbol">p</div>
                                         <span className="proj-status">New</span>
                                        </div>
                                        <h3>{project.name}</h3>
                                        <p>{project.description || "no description"}</p>
                                    </article>
                                ))}
                            </div>
                        )}
                </section>
            </section>

            {showForm &&(
                <div className="proj-backdrop">
                    <section className="proj-modal" role="dialog" aria-modal="true" aria-labelby="proj-modalTitle">
                        <div className="modal-heading">
                            <div>
                                <h2 id="proj-modalTitle">create a project</h2>
                                <p>name your project to start</p>
                            </div>

                            <button type="button" className="modal-close" 
                              onClick={()=> setShowForm(false)} aria-label="Close">x</button>
                        </div>

                        <form onSubmit={handleProjectCreate}>
                            <label htmlFor="proj-name">project name</label>
                            <input id="project-name" type="text" value={projectName} 
                               onChange={(e)=> setProjectName(e.target.value)}
                              required maxLength={100} autoFocus
                            />

                            <label htmlFor="proj-desc">description</label>
                            <textarea id="proj-desc" value={description}                     
                             onChange={(e)=> setDescription(e.target.value)}
                             rows={3} maxLength={500}
                            />

                            <div className="modal-actions">
                                <button type="button" className="cancel-btn"
                                  onClick={()=> setShowForm(false)}>cancel</button>

                                <button type="submit" className="add-projBtn">create project</button>
                            </div>


                        </form>
                    </section>
                </div>
            )}
           
        </main>
    );
}

export default Dashboard