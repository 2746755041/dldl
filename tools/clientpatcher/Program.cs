using System.Net;
using System.Net.Security;
using System.Security.Cryptography.X509Certificates;
using Mono.Cecil;
using Mono.Cecil.Cil;

var targetPath = args.Length > 0
    ? Path.GetFullPath(args[0])
    : @"C:\Program Files (x86)\37dldl_hsdj\dldl_hsdj_Data\Managed\Assembly-CSharp.dll";

if (!File.Exists(targetPath))
{
    Console.Error.WriteLine($"target assembly not found: {targetPath}");
    return 1;
}

var backupPath = targetPath + ".pre_tls_patch.bak";
if (!File.Exists(backupPath))
{
    File.Copy(targetPath, backupPath, overwrite: false);
}

var resolver = new DefaultAssemblyResolver();
AddSearchDirectory(resolver, Path.GetDirectoryName(targetPath)!);
AddSearchDirectory(resolver, @"C:\Program Files (x86)\37dldl_hsdj\dldl_hsdj_Data\Managed");

using var assembly = AssemblyDefinition.ReadAssembly(targetPath, new ReaderParameters
{
    InMemory = true,
    ReadWrite = false,
    AssemblyResolver = resolver,
});
var module = assembly.MainModule;

if (module.Types.Any(t => t.Namespace == "Codex.Client" && t.Name == "LocalDevTls"))
{
    Console.WriteLine("assembly already contains local TLS patch");
    return 0;
}

var helper = InjectTlsHelper(module);
PatchUnityWebRequests(module, helper.AttachMethod);
PatchHttpRequestHelpers(module, helper.EnableMethod);

var tempPath = targetPath + ".patched";
assembly.Write(tempPath);
File.Copy(tempPath, targetPath, overwrite: true);
File.Delete(tempPath);

Console.WriteLine($"patched {targetPath}");
Console.WriteLine($"backup  {backupPath}");
return 0;

static void PatchUnityWebRequests(ModuleDefinition module, MethodDefinition attachMethod)
{
    var attachRef = module.ImportReference(attachMethod);
    foreach (var type in AllTypes(module.Types))
    {
        if (type.Namespace == "Codex.Client")
        {
            continue;
        }

        foreach (var method in type.Methods.Where(m => m.HasBody))
        {
            var body = method.Body;
            var instructions = body.Instructions.ToArray();
            var il = body.GetILProcessor();
            var modified = false;

            foreach (var instruction in instructions)
            {
                if (!TryGetUnityRequestFactory(instruction, out _))
                {
                    continue;
                }

                il.InsertAfter(instruction, il.Create(OpCodes.Call, attachRef));
                modified = true;
            }

            if (modified)
            {
                body.MaxStackSize = Math.Max(body.MaxStackSize, 3);
            }
        }
    }
}

static void PatchHttpRequestHelpers(ModuleDefinition module, MethodDefinition enableMethod)
{
    var enableRef = module.ImportReference(enableMethod);
    var bkgType = module.Types.FirstOrDefault(t => t.Namespace == "Core.Net.Http" && t.Name == "bkg");
    if (bkgType is null)
    {
        return;
    }

    foreach (var method in bkgType.Methods.Where(m => m.HasBody && !m.IsConstructor))
    {
        var first = method.Body.Instructions.FirstOrDefault();
        if (first is null)
        {
            continue;
        }

        method.Body.GetILProcessor().InsertBefore(first, Instruction.Create(OpCodes.Call, enableRef));
        method.Body.MaxStackSize = Math.Max(method.Body.MaxStackSize, 4);
    }
}

static bool TryGetUnityRequestFactory(Instruction instruction, out MethodReference? factory)
{
    factory = instruction.Operand as MethodReference;
    if (factory is null)
    {
        return false;
    }

    var createsWithNew = instruction.OpCode == OpCodes.Newobj &&
                         factory.DeclaringType.FullName == "UnityEngine.Networking.UnityWebRequest";
    if (createsWithNew)
    {
        return true;
    }

    if (instruction.OpCode != OpCodes.Call && instruction.OpCode != OpCodes.Callvirt)
    {
        return false;
    }

    if (factory.ReturnType.FullName != "UnityEngine.Networking.UnityWebRequest")
    {
        return false;
    }

    return factory.DeclaringType.FullName is "UnityEngine.Networking.UnityWebRequest"
        or "UnityEngine.Networking.UnityWebRequestAssetBundle";
}

static IEnumerable<TypeDefinition> AllTypes(IEnumerable<TypeDefinition> roots)
{
    foreach (var type in roots)
    {
        yield return type;
        foreach (var nested in AllTypes(type.NestedTypes))
        {
            yield return nested;
        }
    }
}

static void AddSearchDirectory(DefaultAssemblyResolver resolver, string path)
{
    if (Directory.Exists(path))
    {
        resolver.AddSearchDirectory(path);
    }
}

static HelperRefs InjectTlsHelper(ModuleDefinition module)
{
    var objectType = module.TypeSystem.Object;
    var voidType = module.TypeSystem.Void;
    var boolType = module.TypeSystem.Boolean;
    var byteArrayType = new ArrayType(module.TypeSystem.Byte);
    var unityWebRequestType = FindOrCreateTypeReference(
        module,
        "UnityEngine.UnityWebRequestModule",
        "UnityEngine.Networking",
        "UnityWebRequest");
    var certificateHandlerType = FindOrCreateTypeReference(
        module,
        "UnityEngine.UnityWebRequestModule",
        "UnityEngine.Networking",
        "CertificateHandler");

    var helperType = new TypeDefinition(
        "Codex.Client",
        "LocalDevTls",
        TypeAttributes.Public | TypeAttributes.Abstract | TypeAttributes.Sealed | TypeAttributes.Class,
        objectType);
    module.Types.Add(helperType);

    var handlerType = new TypeDefinition(
        "Codex.Client",
        "LocalDevTrustAllCertificateHandler",
        TypeAttributes.Public | TypeAttributes.Class | TypeAttributes.BeforeFieldInit,
        certificateHandlerType);
    module.Types.Add(handlerType);

    var enabledField = new FieldDefinition(
        "_enabled",
        FieldAttributes.Private | FieldAttributes.Static,
        boolType);
    helperType.Fields.Add(enabledField);

    var certHandlerCtorRef = new MethodReference(".ctor", voidType, certificateHandlerType)
    {
        HasThis = true,
    };
    var handlerCtor = new MethodDefinition(
        ".ctor",
        MethodAttributes.Public | MethodAttributes.HideBySig | MethodAttributes.SpecialName | MethodAttributes.RTSpecialName,
        voidType);
    handlerCtor.Body.Instructions.Add(Instruction.Create(OpCodes.Ldarg_0));
    handlerCtor.Body.Instructions.Add(Instruction.Create(OpCodes.Call, module.ImportReference(certHandlerCtorRef)));
    handlerCtor.Body.Instructions.Add(Instruction.Create(OpCodes.Ret));
    handlerType.Methods.Add(handlerCtor);

    var validateMethod = new MethodDefinition(
        "ValidateCertificate",
        MethodAttributes.Family | MethodAttributes.Virtual | MethodAttributes.HideBySig,
        boolType);
    validateMethod.Parameters.Add(new ParameterDefinition("certificateData", ParameterAttributes.None, byteArrayType));
    validateMethod.Body.Instructions.Add(Instruction.Create(OpCodes.Ldc_I4_1));
    validateMethod.Body.Instructions.Add(Instruction.Create(OpCodes.Ret));
    handlerType.Methods.Add(validateMethod);

    var certHandlerValidateRef = new MethodReference("ValidateCertificate", boolType, certificateHandlerType)
    {
        HasThis = true,
    };
    certHandlerValidateRef.Parameters.Add(new ParameterDefinition(byteArrayType));
    validateMethod.Overrides.Add(module.ImportReference(certHandlerValidateRef));

    var enableMethod = new MethodDefinition(
        "Enable",
        MethodAttributes.Public | MethodAttributes.Static | MethodAttributes.HideBySig,
        voidType);
    helperType.Methods.Add(enableMethod);

    var enableBody = enableMethod.Body;
    var enableIl = enableBody.GetILProcessor();
    var done = Instruction.Create(OpCodes.Ret);
    var acceptMethod = new MethodDefinition(
        "AcceptAll",
        MethodAttributes.Private | MethodAttributes.Static | MethodAttributes.HideBySig,
        boolType);
    acceptMethod.Parameters.Add(new ParameterDefinition("sender", ParameterAttributes.None, module.ImportReference(typeof(object))));
    acceptMethod.Parameters.Add(new ParameterDefinition("certificate", ParameterAttributes.None, module.ImportReference(typeof(X509Certificate))));
    acceptMethod.Parameters.Add(new ParameterDefinition("chain", ParameterAttributes.None, module.ImportReference(typeof(X509Chain))));
    acceptMethod.Parameters.Add(new ParameterDefinition("sslPolicyErrors", ParameterAttributes.None, module.ImportReference(typeof(SslPolicyErrors))));
    acceptMethod.Body.Instructions.Add(Instruction.Create(OpCodes.Ldc_I4_1));
    acceptMethod.Body.Instructions.Add(Instruction.Create(OpCodes.Ret));
    helperType.Methods.Add(acceptMethod);

    var callbackCtor = module.ImportReference(typeof(RemoteCertificateValidationCallback)
        .GetConstructor(new[] { typeof(object), typeof(IntPtr) })!);
    var setCallback = module.ImportReference(typeof(ServicePointManager)
        .GetProperty(nameof(ServicePointManager.ServerCertificateValidationCallback))!
        .SetMethod!);
    enableIl.Append(Instruction.Create(OpCodes.Ldsfld, enabledField));
    enableIl.Append(Instruction.Create(OpCodes.Brtrue_S, done));
    enableIl.Append(Instruction.Create(OpCodes.Ldnull));
    enableIl.Append(Instruction.Create(OpCodes.Ldftn, acceptMethod));
    enableIl.Append(Instruction.Create(OpCodes.Newobj, callbackCtor));
    enableIl.Append(Instruction.Create(OpCodes.Call, setCallback));
    enableIl.Append(Instruction.Create(OpCodes.Ldc_I4_1));
    enableIl.Append(Instruction.Create(OpCodes.Stsfld, enabledField));
    enableIl.Append(done);
    enableBody.MaxStackSize = 4;

    var attachMethod = new MethodDefinition(
        "Attach",
        MethodAttributes.Public | MethodAttributes.Static | MethodAttributes.HideBySig,
        unityWebRequestType);
    attachMethod.Parameters.Add(new ParameterDefinition("request", ParameterAttributes.None, unityWebRequestType));
    helperType.Methods.Add(attachMethod);

    var setCertHandler = new MethodReference("set_certificateHandler", voidType, unityWebRequestType)
    {
        HasThis = true,
    };
    setCertHandler.Parameters.Add(new ParameterDefinition(certificateHandlerType));

    var attachBody = attachMethod.Body;
    var attachIl = attachBody.GetILProcessor();
    var requestNull = Instruction.Create(OpCodes.Ldarg_0);
    attachIl.Append(Instruction.Create(OpCodes.Call, enableMethod));
    attachIl.Append(Instruction.Create(OpCodes.Ldarg_0));
    attachIl.Append(Instruction.Create(OpCodes.Brfalse_S, requestNull));
    attachIl.Append(Instruction.Create(OpCodes.Ldarg_0));
    attachIl.Append(Instruction.Create(OpCodes.Newobj, handlerCtor));
    attachIl.Append(Instruction.Create(OpCodes.Callvirt, module.ImportReference(setCertHandler)));
    attachIl.Append(requestNull);
    attachIl.Append(Instruction.Create(OpCodes.Ret));
    attachBody.MaxStackSize = 3;

    return new HelperRefs(enableMethod, attachMethod);
}

static TypeReference FindOrCreateTypeReference(
    ModuleDefinition module,
    string assemblyName,
    string typeNamespace,
    string typeName)
{
    var fullName = typeNamespace + "." + typeName;
    var existing = module.GetTypeReferences().FirstOrDefault(t => t.FullName == fullName);
    if (existing is not null)
    {
        return existing;
    }

    var scope = module.AssemblyReferences.FirstOrDefault(r => r.Name == assemblyName);
    if (scope is null)
    {
        throw new InvalidOperationException($"missing assembly reference: {assemblyName}");
    }

    return new TypeReference(typeNamespace, typeName, module, scope);
}

internal sealed record HelperRefs(MethodDefinition EnableMethod, MethodDefinition AttachMethod);
