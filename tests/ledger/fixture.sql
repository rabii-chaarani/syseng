-- The initial rows reproduce a dependency whose consumer was originally
-- recorded first. The native verifiers start with their original prerequisites.

CREATE TABLE metadata (name TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE tasks (
 id TEXT PRIMARY KEY, label TEXT NOT NULL, work_item TEXT NOT NULL,
 batch INTEGER NOT NULL, batch_position INTEGER NOT NULL, serial_order INTEGER NOT NULL UNIQUE,
 outcome TEXT NOT NULL, model_elements TEXT NOT NULL, verification_cases TEXT NOT NULL,
 state TEXT NOT NULL DEFAULT 'pending', agent TEXT, updated_at TEXT, detail TEXT,
 phase TEXT, implementation_task TEXT REFERENCES tasks(id), expected_behavior TEXT, verification_tests TEXT,
 UNIQUE(batch, batch_position)
);
CREATE TABLE prerequisites (
 task_id TEXT NOT NULL REFERENCES tasks(id), prerequisite_id TEXT NOT NULL REFERENCES tasks(id), position INTEGER NOT NULL,
 PRIMARY KEY(task_id, prerequisite_id), UNIQUE(task_id, position), CHECK(task_id <> prerequisite_id)
);
CREATE VIEW ready_tasks AS SELECT t.* FROM tasks t WHERE t.state='pending' AND NOT EXISTS (
 SELECT 1 FROM prerequisites p JOIN tasks d ON d.id=p.prerequisite_id WHERE p.task_id=t.id AND d.state<>'completed'
);

WITH initial(id,phase,state,position) AS (VALUES
 ('B.consumer','verification','pending',1),
 ('Other.red','red','pending',2),
 ('A.implement.red','red','completed',3),
 ('A.implement','green','pending',4),
 ('Planning.UC02.red','red','completed',5),
 ('Syseng.assemble','green','completed',6),
 ('MacOSAppleSilicon.ipc','green','completed',7),
 ('MacOSAppleSilicon.worker','green','completed',8),
 ('WindowsX64.ipc','green','completed',9),
 ('WindowsX64.worker','green','completed',10),
 ('MacOSAppleSilicon.verify','verification','pending',11),
 ('WindowsX64.verify','verification','pending',12),
 ('Syseng.integrated-evidence','verification','pending',13)
)
INSERT INTO tasks(id,phase,state,serial_order,batch,batch_position,label,work_item,outcome,model_elements,verification_cases,verification_tests)
SELECT id,phase,state,position,position,1,id,'fixture','Assemble and fingerprint this native build, then observe approved routes','[]','[]','[]' FROM initial;

UPDATE tasks SET agent='original',updated_at='preserved-time',detail='preserved evidence' WHERE state='completed';
UPDATE tasks SET implementation_task='A.implement' WHERE id='A.implement.red';
UPDATE tasks SET verification_cases='["VC-UC02-10","VC-UC02-11","VC-UC02-14"]',
 verification_tests='[{"id":"VC-UC02-10","useCase":"UC02"},{"id":"VC-UC02-11","useCase":"UC02"},{"id":"VC-UC02-14","useCase":"UC02"}]'
 WHERE id='Planning.UC02.red';

INSERT INTO prerequisites VALUES ('B.consumer','A.implement',1),('A.implement','A.implement.red',1),
	('MacOSAppleSilicon.verify','MacOSAppleSilicon.ipc',1),('MacOSAppleSilicon.verify','MacOSAppleSilicon.worker',2),
	('MacOSAppleSilicon.verify','Syseng.assemble',3),('WindowsX64.verify','Syseng.assemble',1),
	('WindowsX64.verify','WindowsX64.ipc',2),('WindowsX64.verify','WindowsX64.worker',3),
	('Syseng.integrated-evidence','MacOSAppleSilicon.verify',1),('Syseng.integrated-evidence','WindowsX64.verify',2);
