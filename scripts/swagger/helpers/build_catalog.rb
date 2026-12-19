#!/usr/bin/env ruby

require "fileutils"
require "json"
require "yaml"

root = ARGV.fetch(0)
catalog_path = ARGV.fetch(1)
output_dir = ARGV.fetch(2)

catalog = YAML.load_file(catalog_path)
FileUtils.mkdir_p(output_dir)
Dir.children(output_dir).each { |entry| FileUtils.rm_rf(File.join(output_dir, entry)) }
entries = []
tiers = %w[public protected restricted]
methods = %w[get put post delete options head patch trace]

catalog.fetch("projects").each do |project|
  project.fetch("services").each do |service|
    source = File.join(root, project.fetch("root"), service.fetch("spec"))
    abort "Swagger OpenAPI spec not found: #{source}" unless File.file?(source)

    spec = YAML.load_file(source)
    paths = spec.fetch("paths")
    counts = tiers.to_h { |tier| [tier, 0] }
    grouped = tiers.to_h { |tier| [tier, {}] }

    paths.each do |path, path_item|
      path_tiers = path.split("/").select { |segment| tiers.include?(segment.downcase) }.map(&:downcase).uniq
      operations = path_item.keys.select { |key| methods.include?(key.to_s.downcase) }
      abort "Route must belong to one access tier: #{source} #{path}" unless path_tiers.length == 1

      tier = path_tiers.first
      grouped.fetch(tier)[path] = path_item
      counts[tier] += operations.length
    end

    documents = tiers.map do |tier|
      document = spec.merge("paths" => grouped.fetch(tier))
      file_name = "#{service.fetch("key")}-#{tier}.json"
      File.write(File.join(output_dir, file_name), JSON.pretty_generate(document) + "\n")
      { "tier" => tier, "url" => "/generated/#{file_name}", "operations" => counts.fetch(tier) }
    end

    entries << {
      "project" => project.fetch("name"),
      "projectKey" => project.fetch("key"),
      "service" => service.fetch("name"),
      "key" => service.fetch("key"),
      "title" => spec.fetch("info").fetch("title"),
      "documents" => documents,
    }
  end
end

File.write(File.join(output_dir, "catalog.json"), JSON.pretty_generate(entries) + "\n")
puts "Built Swagger catalog for #{entries.length} services and #{tiers.length} access tiers"
