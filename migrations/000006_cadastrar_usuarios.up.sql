-- Cadastra os dois usuários de teste, um de cada papel, para o login funcionar
-- logo depois do "docker compose up". Os hashes saíram do cmd/gerar-hash:
--   lojista@syncvault.local  / senha lojista123
--   vendedor@syncvault.local / senha vendedor123
-- São senhas só de desenvolvimento, e estão no README para quem for corrigir.
INSERT INTO usuarios (nome, email, senha_hash, papel) VALUES
    -- O dono da loja: cadastra produtos e registra vendas.
    ('Lojista', 'lojista@syncvault.local',
     'pbkdf2-sha256$600000$63lfIHnVfsrlgMW3vwq5xQ$opLXQELdIIzp46RU32C/LV/r7LMQsI2Nri7HrlEQIRk', 'LOJISTA'),
    -- Quem atende: só registra vendas.
    ('Vendedor', 'vendedor@syncvault.local',
     'pbkdf2-sha256$600000$tabe0tgEoiE0wz3hrqDU+g$gEx4au4JzaLeOlLAZE6NiMZRLCsZdcRXxJSk34ATLJ8', 'VENDEDOR');
