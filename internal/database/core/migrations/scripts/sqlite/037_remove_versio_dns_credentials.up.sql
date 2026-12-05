update certificate
set parameters = json_remove(parameters, '$.versioPassword')
where provider_id = 'LETS_ENCRYPT';
