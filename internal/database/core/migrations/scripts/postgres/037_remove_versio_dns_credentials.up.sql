update certificate
set parameters = (parameters::jsonb - 'versioPassword')::text
where provider_id = 'LETS_ENCRYPT';
